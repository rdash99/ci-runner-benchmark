package mathx

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrimesCount(t *testing.T) {
	// pi(n) for powers of ten.
	want := map[int]int{10: 4, 100: 25, 1000: 168, 10_000: 1229, 100_000: 9592, 1_000_000: 78498, 10_000_000: 664579}
	for n, c := range want {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			require.Len(t, Primes(n), c)
		})
	}
}

func TestMillerRabinAgreesWithSieve(t *testing.T) {
	primes := Primes(200_000)
	set := make(map[int]bool, len(primes))
	for _, p := range primes {
		set[p] = true
	}
	for block := 0; block < 20; block++ {
		t.Run(fmt.Sprintf("block=%d", block), func(t *testing.T) {
			t.Parallel()
			for n := block * 10_000; n < (block+1)*10_000; n++ {
				if IsProbablePrime(uint64(n)) != set[n] {
					t.Fatalf("disagree at %d", n)
				}
			}
		})
	}
}

func TestLargePrimes(t *testing.T) {
	tests := []struct {
		n    uint64
		want bool
	}{
		{18446744073709551557, true}, // largest 64-bit prime
		{18446744073709551555, false},
		{9223372036854775783, true},
		{3215031751, false}, // strong pseudoprime to bases 2,3,5,7
		{1000000007, true},
		{1000000009, true},
		{1000000011, false},
		{561, false}, // Carmichael
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.n), func(t *testing.T) {
			require.Equal(t, tt.want, IsProbablePrime(tt.n))
		})
	}
}

func TestGCD(t *testing.T) {
	tests := [][3]uint64{{0, 0, 0}, {0, 5, 5}, {12, 18, 6}, {17, 31, 1}, {1 << 40, 1 << 20, 1 << 20}, {270, 192, 6}}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d_%d", tt[0], tt[1]), func(t *testing.T) {
			require.Equal(t, tt[2], GCD(tt[0], tt[1]))
			require.Equal(t, tt[2], GCD(tt[1], tt[0]))
		})
	}
}

func TestModPowFermat(t *testing.T) {
	for _, p := range Primes(500)[1:] {
		t.Run(fmt.Sprint(p), func(t *testing.T) {
			for a := uint64(2); a < 10; a++ {
				if a%uint64(p) == 0 {
					continue
				}
				require.Equal(t, uint64(1), ModPow(a, uint64(p)-1, uint64(p)))
			}
		})
	}
}

func TestFib(t *testing.T) {
	require.Equal(t, "0", Fib(0).String())
	require.Equal(t, "1", Fib(1).String())
	require.Equal(t, "55", Fib(10).String())
	require.Equal(t, "354224848179261915075", Fib(100).String())
	require.Len(t, Fib(10_000).String(), 2090)
}

func TestDescribe(t *testing.T) {
	s, err := Describe([]float64{4, 1, 3, 2, 5})
	require.NoError(t, err)
	require.Equal(t, 5, s.N)
	require.InDelta(t, 3, s.Mean, 1e-12)
	require.InDelta(t, 3, s.Median, 1e-12)
	require.InDelta(t, math.Sqrt(2), s.StdDev, 1e-12)
	require.Equal(t, 1.0, s.Min)
	require.Equal(t, 5.0, s.Max)
	_, err = Describe(nil)
	require.ErrorIs(t, err, ErrNoData)
}

func TestQuantiles(t *testing.T) {
	xs := make([]float64, 101)
	for i := range xs {
		xs[i] = float64(i)
	}
	for _, q := range []float64{0, 0.1, 0.25, 0.5, 0.75, 0.9, 0.99, 1} {
		t.Run(fmt.Sprint(q), func(t *testing.T) {
			require.InDelta(t, q*100, Quantile(xs, q), 1e-9)
		})
	}
}

func TestMatrixIdentity(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{1, 2, 7, 32, 100} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			a := NewMatrix(n, n)
			for i := range a.V {
				a.V[i] = r.Float64()
			}
			got, err := Mul(a, Identity(n))
			require.NoError(t, err)
			require.InDeltaSlice(t, a.V, got.V, 1e-12)
		})
	}
}

func TestMatrixAssociative(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	mk := func(rows, cols int) *Matrix {
		m := NewMatrix(rows, cols)
		for i := range m.V {
			m.V[i] = r.Float64()
		}
		return m
	}
	a, b, c := mk(60, 80), mk(80, 50), mk(50, 70)
	ab, _ := Mul(a, b)
	abc1, _ := Mul(ab, c)
	bc, _ := Mul(b, c)
	abc2, _ := Mul(a, bc)
	require.InDeltaSlice(t, abc1.V, abc2.V, 1e-9)
	_, err := Mul(a, c)
	require.ErrorIs(t, err, ErrShape)
}

func BenchmarkMul(b *testing.B) {
	a := Identity(256)
	for b.Loop() {
		_, _ = Mul(a, a)
	}
}
