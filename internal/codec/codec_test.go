package codec

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"

	"github.com/rdash99/ci-runner-benchmark/internal/corpus"
)

func TestRoundTrip(t *testing.T) {
	sizes := []int{0, 1, 4 << 10, 512 << 10}
	for _, alg := range Algorithms() {
		for _, lvl := range Levels() {
			for _, kind := range corpus.Kinds() {
				for _, size := range sizes {
					name := fmt.Sprintf("%s/%s/%s/%d", alg, lvl, kind, size)
					t.Run(name, func(t *testing.T) {
						t.Parallel()
						src := corpus.Generate(kind, size, uint64(size)+7)
						c, err := Compress(alg, lvl, src)
						require.NoError(t, err)
						got, err := Decompress(alg, c)
						require.NoError(t, err)
						if !bytes.Equal(got, src) {
							t.Fatalf("round trip mismatch: got %d bytes, want %d", len(got), len(src))
						}
					})
				}
			}
		}
	}
}

func TestCompressionRatios(t *testing.T) {
	src := corpus.Generate(corpus.Text, 1<<20, 1)
	for _, alg := range Algorithms() {
		t.Run(string(alg), func(t *testing.T) {
			fast, err := Compress(alg, Fastest, src)
			require.NoError(t, err)
			best, err := Compress(alg, Best, src)
			require.NoError(t, err)
			require.Less(t, len(fast), len(src)/2, "text should compress at least 2x")
			require.LessOrEqual(t, len(best), len(fast)+len(fast)/50, "best should not be much worse than fastest")
		})
	}
}

func TestRandomDoesNotShrink(t *testing.T) {
	src := corpus.Generate(corpus.Random, 256<<10, 3)
	for _, alg := range Algorithms() {
		t.Run(string(alg), func(t *testing.T) {
			c, err := Compress(alg, Default, src)
			require.NoError(t, err)
			require.Greater(t, len(c), len(src)*95/100)
		})
	}
}

func TestUnknownAlgorithm(t *testing.T) {
	_, err := Compress("lz77", Default, []byte("x"))
	require.ErrorIs(t, err, ErrUnknownAlgorithm)
	_, err = Decompress("lz77", []byte("x"))
	require.ErrorIs(t, err, ErrUnknownAlgorithm)
}

func TestCorruptInput(t *testing.T) {
	for _, alg := range Algorithms() {
		t.Run(string(alg), func(t *testing.T) {
			c, err := Compress(alg, Default, corpus.Generate(corpus.Mixed, 64<<10, 9))
			require.NoError(t, err)
			c = c[:len(c)/2]
			if _, err := Decompress(alg, c); err == nil {
				t.Fatal("expected an error for truncated input")
			}
		})
	}
}

func TestUvarint(t *testing.T) {
	var values []uint64
	for shift := 0; shift < 64; shift++ {
		v := uint64(1) << shift
		values = append(values, v-1, v, v+1)
	}
	values = append(values, math.MaxUint64)
	for _, v := range values {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			b := PutUvarint(nil, v)
			got, n, err := Uvarint(b)
			require.NoError(t, err)
			require.Equal(t, len(b), n)
			require.Equal(t, v, got)
		})
	}
}

func TestUvarintErrors(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
		want error
	}{
		{"empty", nil, ErrTruncated},
		{"continuation only", []byte{0x80}, ErrTruncated},
		{"long continuation", bytes.Repeat([]byte{0xff}, 9), ErrTruncated},
		{"eleven bytes", bytes.Repeat([]byte{0xff}, 11), ErrOverflow},
		{"tenth byte too big", append(bytes.Repeat([]byte{0xff}, 9), 0x02), ErrOverflow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := Uvarint(tt.in)
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestFrames(t *testing.T) {
	for _, lvl := range Levels() {
		t.Run(lvl.String(), func(t *testing.T) {
			var frames []Frame
			for i, alg := range Algorithms() {
				frames = append(frames, Frame{Alg: alg, Payload: corpus.Generate(corpus.Kinds()[i], 10_000*(i+1), uint64(i))})
			}
			enc, err := EncodeFrames(frames, lvl)
			require.NoError(t, err)
			got, err := DecodeFrames(enc)
			require.NoError(t, err)
			if diff := cmp.Diff(frames, got); diff != "" {
				t.Fatalf("frames differ (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFramesTruncated(t *testing.T) {
	enc, err := EncodeFrames([]Frame{{Alg: Zstd, Payload: []byte("hello, world")}}, Default)
	require.NoError(t, err)
	for cut := 1; cut < len(enc); cut++ {
		if _, err := DecodeFrames(enc[:cut]); err == nil {
			t.Fatalf("cut at %d: expected an error", cut)
		}
	}
}

func BenchmarkCompress(b *testing.B) {
	src := corpus.Generate(corpus.Mixed, 1<<20, 42)
	for _, alg := range Algorithms() {
		b.Run(string(alg), func(b *testing.B) {
			b.SetBytes(int64(len(src)))
			for b.Loop() {
				if _, err := Compress(alg, Default, src); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
