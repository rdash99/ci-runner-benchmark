// Package mathx has number-theory, statistics and matrix helpers.
package mathx

import (
	"errors"
	"math"
	"math/big"
	"sort"
)

// Primes returns all primes <= n (sieve of Eratosthenes).
func Primes(n int) []int {
	if n < 2 {
		return nil
	}
	composite := make([]bool, n+1)
	var out []int
	for i := 2; i <= n; i++ {
		if composite[i] {
			continue
		}
		out = append(out, i)
		for j := i * i; j <= n; j += i {
			composite[j] = true
		}
	}
	return out
}

// GCD is the greatest common divisor.
func GCD(a, b uint64) uint64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// ModPow computes base^exp mod m without overflow.
func ModPow(base, exp, m uint64) uint64 {
	if m == 1 {
		return 0
	}
	r := new(big.Int).Exp(new(big.Int).SetUint64(base), new(big.Int).SetUint64(exp), new(big.Int).SetUint64(m))
	return r.Uint64()
}

// IsProbablePrime is a deterministic Miller-Rabin for 64-bit inputs.
func IsProbablePrime(n uint64) bool {
	if n < 2 {
		return false
	}
	for _, p := range []uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37} {
		if n%p == 0 {
			return n == p
		}
	}
	d, s := n-1, 0
	for d%2 == 0 {
		d /= 2
		s++
	}
	nb := new(big.Int).SetUint64(n)
	for _, a := range []uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37} {
		x := new(big.Int).Exp(new(big.Int).SetUint64(a), new(big.Int).SetUint64(d), nb)
		if x.Uint64() == 1 || x.Uint64() == n-1 {
			continue
		}
		composite := true
		for r := 1; r < s; r++ {
			x.Mul(x, x).Mod(x, nb)
			if x.Uint64() == n-1 {
				composite = false
				break
			}
		}
		if composite {
			return false
		}
	}
	return true
}

// Fib returns the nth Fibonacci number.
func Fib(n int) *big.Int {
	a, b := big.NewInt(0), big.NewInt(1)
	for i := 0; i < n; i++ {
		a.Add(a, b)
		a, b = b, a
	}
	return a
}

// ErrNoData is returned for statistics of an empty sample.
var ErrNoData = errors.New("mathx: empty sample")

// Stats summarises a sample.
type Stats struct {
	N                    int
	Mean, Median, StdDev float64
	Min, Max, P90, P99   float64
}

// Describe computes summary statistics.
func Describe(xs []float64) (Stats, error) {
	if len(xs) == 0 {
		return Stats{}, ErrNoData
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	var sum float64
	for _, x := range s {
		sum += x
	}
	mean := sum / float64(len(s))
	var sq float64
	for _, x := range s {
		sq += (x - mean) * (x - mean)
	}
	return Stats{
		N: len(s), Mean: mean, Median: Quantile(s, 0.5),
		StdDev: math.Sqrt(sq / float64(len(s))),
		Min:    s[0], Max: s[len(s)-1], P90: Quantile(s, 0.9), P99: Quantile(s, 0.99),
	}, nil
}

// Quantile returns the q-quantile of sorted (linear interpolation).
func Quantile(sorted []float64, q float64) float64 {
	if len(sorted) == 1 {
		return sorted[0]
	}
	pos := q * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	return sorted[lo] + (sorted[hi]-sorted[lo])*(pos-float64(lo))
}

// Matrix is a dense row-major matrix.
type Matrix struct {
	R, C int
	V    []float64
}

// NewMatrix returns an r x c zero matrix.
func NewMatrix(r, c int) *Matrix { return &Matrix{r, c, make([]float64, r*c)} }

// At returns element (i, j).
func (m *Matrix) At(i, j int) float64 { return m.V[i*m.C+j] }

// Set sets element (i, j).
func (m *Matrix) Set(i, j int, v float64) { m.V[i*m.C+j] = v }

// ErrShape is returned for incompatible matrix shapes.
var ErrShape = errors.New("mathx: incompatible shapes")

// Mul returns a*b (cache-friendly i-k-j loop).
func Mul(a, b *Matrix) (*Matrix, error) {
	if a.C != b.R {
		return nil, ErrShape
	}
	out := NewMatrix(a.R, b.C)
	for i := 0; i < a.R; i++ {
		for k := 0; k < a.C; k++ {
			aik := a.V[i*a.C+k]
			row := b.V[k*b.C : (k+1)*b.C]
			o := out.V[i*out.C : (i+1)*out.C]
			for j, bkj := range row {
				o[j] += aik * bkj
			}
		}
	}
	return out, nil
}

// Identity returns the n x n identity.
func Identity(n int) *Matrix {
	m := NewMatrix(n, n)
	for i := 0; i < n; i++ {
		m.Set(i, i, 1)
	}
	return m
}
