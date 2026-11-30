package textproc

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/google/go-cmp/cmp"

	"github.com/rdash99/ci-runner-benchmark/internal/corpus"
)

func TestNormalize(t *testing.T) {
	tests := map[string]struct{ a, b string }{
		"case":        {"HELLO", "hello"},
		"composed":    {"café", "café"},
		"sharp s":     {"Straße", "STRASSE"},
		"greek sigma": {"Σας", "σασ"},
		"mixed":       {"Ångström", "ångström"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if Normalize(tt.a) != Normalize(tt.b) {
				t.Fatalf("%q and %q should normalize equal: %q vs %q", tt.a, tt.b, Normalize(tt.a), Normalize(tt.b))
			}
		})
	}
}

func TestTokenize(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"one", []string{"one"}},
		{"Hello, World!", []string{"hello", "world"}},
		{"a1 b2--c3", []string{"a1", "b2", "c3"}},
		{"  spaced\tout\nlines ", []string{"spaced", "out", "lines"}},
		{"café CAFÉ", []string{"café", "café"}},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if diff := cmp.Diff(tt.want, Tokenize(tt.in)); diff != "" {
				t.Fatal(diff)
			}
		})
	}
}

func TestTopK(t *testing.T) {
	text := "b a c a b a d"
	want := []WordCount{{"a", 3}, {"b", 2}, {"c", 1}}
	if diff := cmp.Diff(want, TopK(text, 3)); diff != "" {
		t.Fatal(diff)
	}
	if got := TopK(text, 100); len(got) != 4 {
		t.Fatalf("got %d words, want 4", len(got))
	}
}

func TestTopKOnCorpus(t *testing.T) {
	text := string(corpus.Generate(corpus.Text, 1<<20, 2))
	top := TopK(text, 10)
	for i := 1; i < len(top); i++ {
		if top[i].Count > top[i-1].Count {
			t.Fatalf("not sorted at %d: %v", i, top)
		}
	}
}

func TestLevenshtein(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"a", "", 1},
		{"", "abc", 3},
		{"kitten", "sitting", 3},
		{"flaw", "lawn", 2},
		{"gumbo", "gambol", 2},
		{"book", "back", 2},
		{"été", "ete", 2},
		{"same", "same", 0},
		{"abcdef", "azced", 3},
	}
	for _, tt := range tests {
		t.Run(tt.a+"_"+tt.b, func(t *testing.T) {
			if got := Levenshtein(tt.a, tt.b); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
			if got := Levenshtein(tt.b, tt.a); got != tt.want {
				t.Fatalf("not symmetric: got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestWrap(t *testing.T) {
	text := string(corpus.Generate(corpus.Text, 20_000, 4))
	for _, width := range []int{10, 20, 40, 80, 120} {
		t.Run(fmt.Sprintf("width=%d", width), func(t *testing.T) {
			lines := Wrap(text, width)
			for _, l := range lines {
				// A line may only exceed the width when it is one long word.
				if utf8.RuneCountInString(l) > width && len(strings.Fields(l)) > 1 {
					t.Fatalf("line exceeds %d: %q", width, l)
				}
			}
			if strings.Join(lines, " ") != strings.Join(strings.Fields(text), " ") {
				t.Fatal("wrapping lost or reordered words")
			}
		})
	}
}

func TestTitle(t *testing.T) {
	if got := Title("the quick brown fox"); got != "The Quick Brown Fox" {
		t.Fatalf("got %q", got)
	}
}
