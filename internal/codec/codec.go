// Package codec wraps a few compression formats behind one interface and
// provides a small varint-framed container format.
package codec

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/klauspost/compress/s2"
	"github.com/klauspost/compress/zstd"
)

// Algorithm names a compression format.
type Algorithm string

const (
	Gzip  Algorithm = "gzip"
	Flate Algorithm = "flate"
	Zstd  Algorithm = "zstd"
	S2    Algorithm = "s2"
)

// Level is a coarse, format-independent compression level.
type Level int

const (
	Fastest Level = iota
	Default
	Best
)

func (l Level) String() string {
	switch l {
	case Fastest:
		return "fastest"
	case Default:
		return "default"
	case Best:
		return "best"
	}
	return fmt.Sprintf("level(%d)", int(l))
}

// Algorithms lists every supported algorithm.
func Algorithms() []Algorithm { return []Algorithm{Gzip, Flate, Zstd, S2} }

// Levels lists every supported level.
func Levels() []Level { return []Level{Fastest, Default, Best} }

// ErrUnknownAlgorithm is returned for an unsupported Algorithm.
var ErrUnknownAlgorithm = errors.New("codec: unknown algorithm")

func stdLevel(l Level) int {
	switch l {
	case Fastest:
		return flate.BestSpeed
	case Best:
		return flate.BestCompression
	}
	return flate.DefaultCompression
}

func zstdLevel(l Level) zstd.EncoderLevel {
	switch l {
	case Fastest:
		return zstd.SpeedFastest
	case Best:
		return zstd.SpeedBetterCompression
	}
	return zstd.SpeedDefault
}

// Compress compresses src with alg at level l.
func Compress(alg Algorithm, l Level, src []byte) ([]byte, error) {
	var buf bytes.Buffer
	switch alg {
	case Gzip:
		w, err := gzip.NewWriterLevel(&buf, stdLevel(l))
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(src); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
	case Flate:
		w, err := flate.NewWriter(&buf, stdLevel(l))
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(src); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
	case Zstd:
		enc, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstdLevel(l)))
		if err != nil {
			return nil, err
		}
		defer enc.Close()
		return enc.EncodeAll(src, make([]byte, 0, len(src)/2)), nil
	case S2:
		switch l {
		case Fastest:
			return s2.Encode(nil, src), nil
		case Best:
			return s2.EncodeBest(nil, src), nil
		}
		return s2.EncodeBetter(nil, src), nil
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnknownAlgorithm, alg)
	}
	return buf.Bytes(), nil
}

// Decompress reverses Compress.
func Decompress(alg Algorithm, src []byte) ([]byte, error) {
	switch alg {
	case Gzip:
		r, err := gzip.NewReader(bytes.NewReader(src))
		if err != nil {
			return nil, err
		}
		defer r.Close()
		return io.ReadAll(r)
	case Flate:
		r := flate.NewReader(bytes.NewReader(src))
		defer r.Close()
		return io.ReadAll(r)
	case Zstd:
		dec, err := zstd.NewReader(nil)
		if err != nil {
			return nil, err
		}
		defer dec.Close()
		return dec.DecodeAll(src, nil)
	case S2:
		return s2.Decode(nil, src)
	}
	return nil, fmt.Errorf("%w: %q", ErrUnknownAlgorithm, alg)
}

// PutUvarint appends the varint encoding of v to dst.
func PutUvarint(dst []byte, v uint64) []byte {
	for v >= 0x80 {
		dst = append(dst, byte(v)|0x80)
		v >>= 7
	}
	return append(dst, byte(v))
}

// ErrTruncated is returned when a varint or frame ends early.
var ErrTruncated = errors.New("codec: truncated input")

// ErrOverflow is returned for a varint longer than 64 bits.
var ErrOverflow = errors.New("codec: varint overflows uint64")

// Uvarint decodes a varint from src, returning the value and bytes read.
func Uvarint(src []byte) (uint64, int, error) {
	var v uint64
	var shift uint
	for i, b := range src {
		if i == binary.MaxVarintLen64 {
			return 0, 0, ErrOverflow
		}
		if b < 0x80 {
			if i == binary.MaxVarintLen64-1 && b > 1 {
				return 0, 0, ErrOverflow
			}
			return v | uint64(b)<<shift, i + 1, nil
		}
		v |= uint64(b&0x7f) << shift
		shift += 7
	}
	return 0, 0, ErrTruncated
}

// Frame is one record of the container format.
type Frame struct {
	Alg     Algorithm
	Payload []byte // uncompressed
}

var algIDs = map[Algorithm]byte{Gzip: 1, Flate: 2, Zstd: 3, S2: 4}

func algFromID(id byte) (Algorithm, bool) {
	for a, i := range algIDs {
		if i == id {
			return a, true
		}
	}
	return "", false
}

// EncodeFrames writes frames as [alg id][uvarint len][compressed bytes]...
func EncodeFrames(frames []Frame, l Level) ([]byte, error) {
	var out []byte
	for _, f := range frames {
		id, ok := algIDs[f.Alg]
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownAlgorithm, f.Alg)
		}
		c, err := Compress(f.Alg, l, f.Payload)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
		out = PutUvarint(out, uint64(len(c)))
		out = append(out, c...)
	}
	return out, nil
}

// DecodeFrames reverses EncodeFrames.
func DecodeFrames(src []byte) ([]Frame, error) {
	var frames []Frame
	for len(src) > 0 {
		alg, ok := algFromID(src[0])
		if !ok {
			return nil, fmt.Errorf("%w: id %d", ErrUnknownAlgorithm, src[0])
		}
		n, used, err := Uvarint(src[1:])
		if err != nil {
			return nil, err
		}
		src = src[1+used:]
		if uint64(len(src)) < n {
			return nil, ErrTruncated
		}
		p, err := Decompress(alg, src[:n])
		if err != nil {
			return nil, err
		}
		frames = append(frames, Frame{Alg: alg, Payload: p})
		src = src[n:]
	}
	return frames, nil
}
