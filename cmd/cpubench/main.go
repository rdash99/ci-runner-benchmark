// Command cpubench runs a fixed CPU-bound workload (compression, hashing,
// a matrix multiply and a prime sieve) and reports throughput.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"hash/crc32"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/cespare/xxhash/v2"

	"github.com/rdash99/ci-runner-benchmark/internal/codec"
	"github.com/rdash99/ci-runner-benchmark/internal/corpus"
	"github.com/rdash99/ci-runner-benchmark/internal/mathx"
)

// Result is one measured operation.
type Result struct {
	Name    string  `json:"name"`
	Seconds float64 `json:"seconds"`
	MBps    float64 `json:"mb_per_s,omitempty"`
}

func main() {
	sizeMB := flag.Int("size-mb", 64, "corpus size in MiB")
	out := flag.String("out", "", "write results as JSON to this file")
	flag.Parse()

	n := *sizeMB << 20
	data := append(corpus.Generate(corpus.Mixed, n/2, 1), corpus.Generate(corpus.Text, n-n/2, 2)...)
	mb := float64(n) / (1 << 20)
	var results []Result
	measure := func(name string, bytes float64, f func()) {
		start := time.Now()
		f()
		s := time.Since(start).Seconds()
		r := Result{Name: name, Seconds: s}
		if bytes > 0 {
			r.MBps = bytes / s
		}
		results = append(results, r)
		fmt.Printf("%-28s %8.3fs", name, s)
		if r.MBps > 0 {
			fmt.Printf(" %10.1f MiB/s", r.MBps)
		}
		fmt.Println()
	}

	for _, c := range []struct {
		alg codec.Algorithm
		lvl codec.Level
	}{{codec.Zstd, codec.Fastest}, {codec.Zstd, codec.Default}, {codec.Zstd, codec.Best}, {codec.Gzip, codec.Default}, {codec.S2, codec.Default}} {
		var comp []byte
		measure(fmt.Sprintf("compress %s/%s", c.alg, c.lvl), mb, func() {
			var err error
			if comp, err = codec.Compress(c.alg, c.lvl, data); err != nil {
				panic(err)
			}
		})
		measure(fmt.Sprintf("decompress %s/%s", c.alg, c.lvl), mb, func() {
			if _, err := codec.Decompress(c.alg, comp); err != nil {
				panic(err)
			}
		})
	}
	measure("sha256", mb, func() { sha256.Sum256(data) })
	measure("xxhash64", mb, func() { xxhash.Sum64(data) })
	measure("crc32c", mb, func() { crc32.Checksum(data, crc32.MakeTable(crc32.Castagnoli)) })

	// The same hashing split across all cores, for multi-core throughput.
	cores := runtime.GOMAXPROCS(0)
	measure(fmt.Sprintf("sha256 x%d cores", cores), mb*float64(cores), func() {
		var wg sync.WaitGroup
		for i := 0; i < cores; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); sha256.Sum256(data) }()
		}
		wg.Wait()
	})
	measure("matrix 384x384 multiply", 0, func() {
		a := mathx.Identity(384)
		for i := range a.V {
			a.V[i] += float64(i%7) / 7
		}
		for i := 0; i < 3; i++ {
			if _, err := mathx.Mul(a, a); err != nil {
				panic(err)
			}
		}
	})
	measure("prime sieve 3e7", 0, func() { mathx.Primes(30_000_000) })

	var total float64
	for _, r := range results {
		total += r.Seconds
	}
	fmt.Printf("%-28s %8.3fs\n", "total", total)
	if *out != "" {
		b, _ := json.MarshalIndent(map[string]any{"size_mb": *sizeMB, "cores": cores, "total_seconds": total, "results": results}, "", "  ")
		if err := os.WriteFile(*out, b, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
