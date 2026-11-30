package hashing

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rdash99/ci-runner-benchmark/internal/corpus"
)

func leaves(n int) [][]byte {
	out := make([][]byte, n)
	for i := range out {
		out[i] = []byte(fmt.Sprintf("leaf-%04d", i))
	}
	return out
}

func TestProofs(t *testing.T) {
	for n := 1; n <= 40; n++ {
		t.Run(fmt.Sprintf("leaves=%d", n), func(t *testing.T) {
			ls := leaves(n)
			tree, err := Build(ls)
			require.NoError(t, err)
			for i, l := range ls {
				p, err := tree.Proof(i)
				require.NoError(t, err)
				require.True(t, Verify(tree.Root(), l, p), "leaf %d", i)
				require.False(t, Verify(tree.Root(), []byte("forged"), p), "forged leaf %d", i)
			}
		})
	}
}

func TestRootChangesWithAnyLeaf(t *testing.T) {
	ls := leaves(17)
	tree, _ := Build(ls)
	for i := range ls {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			mod := append([][]byte(nil), ls...)
			mod[i] = []byte("changed")
			t2, _ := Build(mod)
			require.NotEqual(t, tree.Root(), t2.Root())
		})
	}
}

func TestBuildEmpty(t *testing.T) {
	_, err := Build(nil)
	require.ErrorIs(t, err, ErrEmpty)
}

func TestProofOutOfRange(t *testing.T) {
	tree, _ := Build(leaves(3))
	for _, i := range []int{-1, 3, 100} {
		_, err := tree.Proof(i)
		require.Error(t, err)
	}
}

func TestChunkReassembles(t *testing.T) {
	for _, kind := range corpus.Kinds() {
		for _, size := range []int{0, 100, 64 << 10, 1 << 20} {
			t.Run(fmt.Sprintf("%s/%d", kind, size), func(t *testing.T) {
				data := corpus.Generate(kind, size, 5)
				chunks := Chunk(data, 2<<10, 13, 64<<10)
				var joined []byte
				for _, c := range chunks {
					require.LessOrEqual(t, len(c), 64<<10)
					joined = append(joined, c...)
				}
				require.True(t, bytes.Equal(data, joined))
			})
		}
	}
}

func TestChunkIsShiftResistant(t *testing.T) {
	data := corpus.Generate(corpus.Random, 2<<20, 11)
	shifted := append([]byte("INSERTED BYTES"), data...)
	a := Chunk(data, 2<<10, 13, 64<<10)
	b := Chunk(shifted, 2<<10, 13, 64<<10)
	set := map[[32]byte]bool{}
	for _, c := range a {
		set[Sum(c).SHA256] = true
	}
	shared := 0
	for _, c := range b {
		if set[Sum(c).SHA256] {
			shared++
		}
	}
	require.Greater(t, shared, len(a)*9/10, "most chunks should survive a prefix insertion")
}

func TestSumKnownValues(t *testing.T) {
	tests := []struct {
		in     string
		crc32c uint32
	}{
		{"", 0},
		{"a", 0xc1d04330},
		{"123456789", 0xe3069283},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			require.Equal(t, tt.crc32c, Sum([]byte(tt.in)).CRC32C)
		})
	}
}

func BenchmarkSum(b *testing.B) {
	data := corpus.Generate(corpus.Random, 1<<20, 1)
	b.SetBytes(int64(len(data)))
	for b.Loop() {
		Sum(data)
	}
}
