// Package hashing provides a Merkle tree and content-defined chunking.
package hashing

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"hash/crc32"

	"github.com/cespare/xxhash/v2"
)

// Digest is a SHA-256 digest.
type Digest [sha256.Size]byte

func leafHash(b []byte) Digest {
	h := sha256.New()
	h.Write([]byte{0})
	h.Write(b)
	var d Digest
	h.Sum(d[:0])
	return d
}

func nodeHash(l, r Digest) Digest {
	h := sha256.New()
	h.Write([]byte{1})
	h.Write(l[:])
	h.Write(r[:])
	var d Digest
	h.Sum(d[:0])
	return d
}

// Tree is a Merkle tree over a list of leaves.
type Tree struct {
	levels [][]Digest // levels[0] = leaves, last = root
}

// ErrEmpty is returned when building a tree with no leaves.
var ErrEmpty = errors.New("hashing: no leaves")

// Build builds a tree. An odd node at the end of a level is promoted.
func Build(leaves [][]byte) (*Tree, error) {
	if len(leaves) == 0 {
		return nil, ErrEmpty
	}
	lvl := make([]Digest, len(leaves))
	for i, l := range leaves {
		lvl[i] = leafHash(l)
	}
	t := &Tree{levels: [][]Digest{lvl}}
	for len(lvl) > 1 {
		next := make([]Digest, 0, (len(lvl)+1)/2)
		for i := 0; i < len(lvl); i += 2 {
			if i+1 == len(lvl) {
				next = append(next, lvl[i])
			} else {
				next = append(next, nodeHash(lvl[i], lvl[i+1]))
			}
		}
		t.levels = append(t.levels, next)
		lvl = next
	}
	return t, nil
}

// Root is the tree's root digest.
func (t *Tree) Root() Digest { return t.levels[len(t.levels)-1][0] }

// ProofStep is one sibling on the path to the root.
type ProofStep struct {
	Sibling Digest
	Left    bool // sibling is on the left
}

// Proof returns the inclusion proof for leaf i.
func (t *Tree) Proof(i int) ([]ProofStep, error) {
	if i < 0 || i >= len(t.levels[0]) {
		return nil, errors.New("hashing: leaf index out of range")
	}
	var p []ProofStep
	for _, lvl := range t.levels[:len(t.levels)-1] {
		sib := i ^ 1
		if sib < len(lvl) {
			p = append(p, ProofStep{Sibling: lvl[sib], Left: sib < i})
		}
		i /= 2
	}
	return p, nil
}

// Verify checks that leaf is included under root.
func Verify(root Digest, leaf []byte, proof []ProofStep) bool {
	d := leafHash(leaf)
	for _, s := range proof {
		if s.Left {
			d = nodeHash(s.Sibling, d)
		} else {
			d = nodeHash(d, s.Sibling)
		}
	}
	return bytes.Equal(d[:], root[:])
}

// Chunk splits data with a gear-hash content-defined chunker, so that an
// insertion only changes the chunks around it.
func Chunk(data []byte, minSize, avgBits, maxSize int) [][]byte {
	mask := uint64(1)<<uint(avgBits) - 1
	var chunks [][]byte
	start := 0
	var h uint64
	for i := 0; i < len(data); i++ {
		h = h<<1 + gear[data[i]]
		size := i - start + 1
		if (size >= minSize && h&mask == 0) || size >= maxSize {
			chunks = append(chunks, data[start:i+1])
			start = i + 1
			h = 0
		}
	}
	if start < len(data) {
		chunks = append(chunks, data[start:])
	}
	return chunks
}

var gear = func() (g [256]uint64) {
	x := uint64(0x2545F4914F6CDD1D)
	for i := range g {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		g[i] = x
	}
	return
}()

// Fingerprint returns cheap and strong checksums of b.
type Fingerprint struct {
	XXH64  uint64
	CRC32C uint32
	SHA256 Digest
}

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

// Sum computes the fingerprint of b.
func Sum(b []byte) Fingerprint {
	return Fingerprint{XXH64: xxhash.Sum64(b), CRC32C: crc32.Checksum(b, castagnoli), SHA256: sha256.Sum256(b)}
}
