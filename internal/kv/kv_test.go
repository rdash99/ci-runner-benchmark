package kv

import (
	"bytes"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	"github.com/rdash99/ci-runner-benchmark/internal/corpus"
)

func fill(t *testing.T, s *Store, n int) map[string][]byte {
	t.Helper()
	want := map[string][]byte{}
	for i := 0; i < n; i++ {
		k := fmt.Sprintf("key/%05d", i)
		v := corpus.Generate(corpus.Mixed, 1+i%300, uint64(i))
		require.NoError(t, s.Put(k, v))
		want[k] = v
		if i%7 == 0 {
			require.NoError(t, s.Delete(k))
			delete(want, k)
		}
	}
	return want
}

func requireContents(t *testing.T, s *Store, want map[string][]byte) {
	t.Helper()
	require.Equal(t, len(want), s.Len())
	for k, v := range want {
		got, ok := s.Get(k)
		require.True(t, ok, k)
		require.True(t, bytes.Equal(v, got), k)
	}
}

func TestReplay(t *testing.T) {
	for _, n := range []int{0, 1, 10, 100, 5000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var wal bytes.Buffer
			s := New(&wal)
			want := fill(t, s, n)
			r, err := Replay(wal.Bytes())
			require.NoError(t, err)
			requireContents(t, r, want)
		})
	}
}

func TestReplayTornTail(t *testing.T) {
	var wal bytes.Buffer
	s := New(&wal)
	fill(t, s, 50)
	full := wal.Bytes()
	for cut := len(full) - 1; cut > len(full)-40; cut-- {
		t.Run(fmt.Sprint(cut), func(t *testing.T) {
			_, err := Replay(full[:cut])
			require.NoError(t, err)
		})
	}
}

func TestReplayCorrupt(t *testing.T) {
	var wal bytes.Buffer
	s := New(&wal)
	fill(t, s, 50)
	b := append([]byte(nil), wal.Bytes()...)
	b[len(b)/3] ^= 0xff
	_, err := Replay(b)
	require.ErrorIs(t, err, ErrCorrupt)
}

func TestSnapshotRoundTrip(t *testing.T) {
	for _, n := range []int{0, 1, 100, 20_000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s := New(nil)
			want := fill(t, s, n)
			snap, err := s.Snapshot()
			require.NoError(t, err)
			r, err := Restore(snap)
			require.NoError(t, err)
			requireContents(t, r, want)
		})
	}
}

func TestKeysPrefix(t *testing.T) {
	s := New(nil)
	for _, k := range []string{"a/1", "a/2", "b/1", "a", "ab"} {
		require.NoError(t, s.Put(k, nil))
	}
	require.Equal(t, []string{"a/1", "a/2"}, s.Keys("a/"))
	require.Equal(t, []string{"a", "a/1", "a/2", "ab"}, s.Keys("a"))
	require.Empty(t, s.Keys("z"))
}

type syncBuffer struct {
	mu sync.Mutex
	bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.Buffer.Write(p)
}

func TestConcurrentWriters(t *testing.T) {
	var wal syncBuffer
	s := New(&wal)
	var g errgroup.Group
	for w := 0; w < 16; w++ {
		g.Go(func() error {
			for i := 0; i < 500; i++ {
				if err := s.Put(fmt.Sprintf("w%02d/%04d", w, i), []byte{byte(w), byte(i)}); err != nil {
					return err
				}
			}
			return nil
		})
	}
	require.NoError(t, g.Wait())
	require.Equal(t, 16*500, s.Len())
	r, err := Replay(wal.Bytes())
	require.NoError(t, err)
	require.Equal(t, 16*500, r.Len())
}
