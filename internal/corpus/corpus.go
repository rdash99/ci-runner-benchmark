// Package corpus generates deterministic test and benchmark inputs.
package corpus

import (
	"math/rand/v2"
	"strings"
)

// Kind is a family of generated data with different compressibility.
type Kind string

const (
	Random Kind = "random" // incompressible
	Text   Kind = "text"   // English-like words
	Zeros  Kind = "zeros"  // trivially compressible
	Mixed  Kind = "mixed"  // log lines with ids and numbers
)

// Kinds lists every Kind.
func Kinds() []Kind { return []Kind{Random, Text, Zeros, Mixed} }

var words = strings.Fields(`the of and to in is was for on that with as by at from it his an were
are which this be or has had but not first one their its new after who they have her she two been
other when there all during into school time may years more most only over city some world would
where later up such used many can state about national out known university united then made
build cache runner network test module package compile link archive source binary release`)

// Generate returns n bytes of kind k, deterministic for a given seed.
func Generate(k Kind, n int, seed uint64) []byte {
	r := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	out := make([]byte, 0, n)
	switch k {
	case Random:
		for len(out) < n {
			v := r.Uint64()
			for i := 0; i < 8 && len(out) < n; i++ {
				out = append(out, byte(v>>(8*i)))
			}
		}
	case Zeros:
		out = out[:n]
	case Text:
		for len(out) < n {
			w := words[r.IntN(len(words))]
			out = append(out, w...)
			if r.IntN(12) == 0 {
				out = append(out, ".\n"...)
			} else {
				out = append(out, ' ')
			}
		}
	default: // Mixed
		levels := []string{"INFO", "WARN", "DEBUG", "ERROR"}
		for len(out) < n {
			out = append(out, levels[r.IntN(len(levels))]...)
			out = append(out, " req="...)
			out = appendHex(out, r.Uint64())
			out = append(out, " ms="...)
			out = appendUint(out, uint64(r.IntN(5000)))
			out = append(out, ' ')
			out = append(out, words[r.IntN(len(words))]...)
			out = append(out, '\n')
		}
	}
	return out[:n]
}

func appendHex(b []byte, v uint64) []byte {
	const hex = "0123456789abcdef"
	for i := 60; i >= 0; i -= 4 {
		b = append(b, hex[(v>>uint(i))&0xf])
	}
	return b
}

func appendUint(b []byte, v uint64) []byte {
	var tmp [20]byte
	i := len(tmp)
	for {
		i--
		tmp[i] = byte('0' + v%10)
		v /= 10
		if v == 0 {
			break
		}
	}
	return append(b, tmp[i:]...)
}
