// Package kv is a small in-memory key-value store with a write-ahead log
// and compressed snapshots.
package kv

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"sort"
	"sync"

	"github.com/klauspost/compress/zstd"
)

const (
	opPut byte = 1
	opDel byte = 2
)

// Store is safe for concurrent use.
type Store struct {
	mu   sync.RWMutex
	data map[string][]byte
	wal  io.Writer
}

// New returns an empty store that logs mutations to wal (may be nil).
func New(wal io.Writer) *Store { return &Store{data: map[string][]byte{}, wal: wal} }

// Get returns the value for key.
func (s *Store) Get(key string) ([]byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	return v, ok
}

// Put sets key to value.
func (s *Store) Put(key string, value []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.log(opPut, key, value); err != nil {
		return err
	}
	s.data[key] = append([]byte(nil), value...)
	return nil
}

// Delete removes key.
func (s *Store) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.log(opDel, key, nil); err != nil {
		return err
	}
	delete(s.data, key)
	return nil
}

// Len is the number of keys.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}

// Keys returns keys with the prefix, sorted.
func (s *Store) Keys(prefix string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []string
	for k := range s.data {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// record: crc32(4) | op(1) | klen uvarint | vlen uvarint | key | value
func (s *Store) log(op byte, key string, value []byte) error {
	if s.wal == nil {
		return nil
	}
	var body []byte
	body = append(body, op)
	body = binary.AppendUvarint(body, uint64(len(key)))
	body = binary.AppendUvarint(body, uint64(len(value)))
	body = append(body, key...)
	body = append(body, value...)
	rec := binary.LittleEndian.AppendUint32(nil, crc32.ChecksumIEEE(body))
	rec = binary.AppendUvarint(rec, uint64(len(body)))
	_, err := s.wal.Write(append(rec, body...))
	return err
}

// ErrCorrupt is returned for a damaged log record.
var ErrCorrupt = errors.New("kv: corrupt log record")

// Replay rebuilds a store from a log. A torn final record is ignored, as
// after a crash mid-write; damage before the end is an error.
func Replay(wal []byte) (*Store, error) {
	s := New(nil)
	for len(wal) > 0 {
		if len(wal) < 5 {
			break // torn tail
		}
		sum := binary.LittleEndian.Uint32(wal)
		n, used := binary.Uvarint(wal[4:])
		if used <= 0 || uint64(len(wal)-4-used) < n {
			break // torn tail
		}
		body := wal[4+used : 4+used+int(n)]
		if crc32.ChecksumIEEE(body) != sum {
			return nil, ErrCorrupt
		}
		op := body[0]
		kl, u1 := binary.Uvarint(body[1:])
		vl, u2 := binary.Uvarint(body[1+u1:])
		rest := body[1+u1+u2:]
		if u1 <= 0 || u2 <= 0 || uint64(len(rest)) != kl+vl {
			return nil, ErrCorrupt
		}
		key := string(rest[:kl])
		switch op {
		case opPut:
			s.data[key] = append([]byte(nil), rest[kl:]...)
		case opDel:
			delete(s.data, key)
		default:
			return nil, ErrCorrupt
		}
		wal = wal[4+used+int(n):]
	}
	return s, nil
}

// Snapshot writes a zstd-compressed snapshot of the store.
func (s *Store) Snapshot() ([]byte, error) {
	keys := s.Keys("")
	var raw bytes.Buffer
	s.mu.RLock()
	for _, k := range keys {
		v := s.data[k]
		raw.Write(binary.AppendUvarint(nil, uint64(len(k))))
		raw.WriteString(k)
		raw.Write(binary.AppendUvarint(nil, uint64(len(v))))
		raw.Write(v)
	}
	s.mu.RUnlock()
	enc, err := zstd.NewWriter(nil)
	if err != nil {
		return nil, err
	}
	defer enc.Close()
	return enc.EncodeAll(raw.Bytes(), nil), nil
}

// Restore loads a snapshot.
func Restore(snap []byte) (*Store, error) {
	dec, err := zstd.NewReader(nil)
	if err != nil {
		return nil, err
	}
	defer dec.Close()
	raw, err := dec.DecodeAll(snap, nil)
	if err != nil {
		return nil, err
	}
	s := New(nil)
	for len(raw) > 0 {
		kl, u := binary.Uvarint(raw)
		if u <= 0 || uint64(len(raw)-u) < kl {
			return nil, ErrCorrupt
		}
		k := string(raw[u : u+int(kl)])
		raw = raw[u+int(kl):]
		vl, u := binary.Uvarint(raw)
		if u <= 0 || uint64(len(raw)-u) < vl {
			return nil, ErrCorrupt
		}
		s.data[k] = append([]byte(nil), raw[u:u+int(vl)]...)
		raw = raw[u+int(vl):]
	}
	return s, nil
}
