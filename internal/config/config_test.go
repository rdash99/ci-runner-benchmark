package config

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
)

const good = `
name: release
timeout: 30m
env:
  MODE: fast
stages:
  - name: fetch
    run: fetch.sh
  - name: build
    run: build.sh
    needs: [fetch]
    parallel: 4
  - name: test
    run: test.sh
    needs: [build]
    retries: 2
  - name: lint
    run: lint.sh
    needs: [fetch]
  - name: publish
    run: publish.sh
    needs: [test, lint]
`

func TestParseGood(t *testing.T) {
	p, err := Parse([]byte(good))
	require.NoError(t, err)
	require.Equal(t, "release", p.Name)
	require.Equal(t, 30*time.Minute, p.Timeout.Duration)
	require.Equal(t, "fast", p.Env["MODE"])
	require.Equal(t, 4, p.Stages[1].Parallel)
	require.Equal(t, 1, p.Stages[0].Parallel)
	waves, err := p.Order()
	require.NoError(t, err)
	want := [][]string{{"fetch"}, {"build", "lint"}, {"test"}, {"publish"}}
	if diff := cmp.Diff(want, waves); diff != "" {
		t.Fatal(diff)
	}
}

func TestDefaults(t *testing.T) {
	p, err := Parse([]byte("name: x\nstages: [{name: a, run: a}]\n"))
	require.NoError(t, err)
	require.Equal(t, 10*time.Minute, p.Timeout.Duration)
}

func TestInvalid(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"no name", "stages: [{name: a, run: a}]", "name is required"},
		{"unnamed stage", "name: x\nstages: [{run: a}]", "stage without a name"},
		{"duplicate", "name: x\nstages: [{name: a, run: a}, {name: a, run: b}]", "duplicate stage"},
		{"no run", "name: x\nstages: [{name: a}]", "run is required"},
		{"retries", "name: x\nstages: [{name: a, run: a, retries: 9}]", "retries must be"},
		{"parallel", "name: x\nstages: [{name: a, run: a, parallel: 100}]", "parallel must be"},
		{"unknown need", "name: x\nstages: [{name: a, run: a, needs: [b]}]", "unknown stage"},
		{"cycle", "name: x\nstages: [{name: a, run: a, needs: [b]}, {name: b, run: b, needs: [a]}]", "cycle"},
		{"self cycle", "name: x\nstages: [{name: a, run: a, needs: [a]}]", "cycle"},
		{"bad duration", "name: x\ntimeout: soon\nstages: []", "invalid duration"},
		{"unknown field", "name: x\nstagez: []", "not found"},
		{"bad yaml", "name: [x", "yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(tt.src))
			require.Error(t, err)
			require.True(t, strings.Contains(err.Error(), tt.want), "error %q should mention %q", err, tt.want)
		})
	}
}

func TestLongChain(t *testing.T) {
	var b strings.Builder
	b.WriteString("name: chain\nstages:\n")
	for i := 0; i < 200; i++ {
		b.WriteString("  - name: s")
		b.WriteString(strings.Repeat("x", i))
		b.WriteString("\n    run: r\n")
		if i > 0 {
			b.WriteString("    needs: [s" + strings.Repeat("x", i-1) + "]\n")
		}
	}
	p, err := Parse([]byte(b.String()))
	require.NoError(t, err)
	waves, err := p.Order()
	require.NoError(t, err)
	require.Len(t, waves, 200)
}
