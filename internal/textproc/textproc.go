// Package textproc has small text-processing helpers.
package textproc

import (
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

// Normalize returns s in NFC with case folded, for comparisons.
func Normalize(s string) string {
	return cases.Fold().String(norm.NFC.String(s))
}

// Tokenize splits s into lower-cased words (letters and digits).
func Tokenize(s string) []string {
	f := func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }
	fields := strings.FieldsFunc(s, f)
	if len(fields) == 0 {
		return nil
	}
	for i, w := range fields {
		fields[i] = Normalize(w)
	}
	return fields
}

// Title returns s in title case for English.
func Title(s string) string { return cases.Title(language.English).String(s) }

// WordCount is a word with its frequency.
type WordCount struct {
	Word  string
	Count int
}

// TopK returns the k most frequent words, ties broken alphabetically.
func TopK(text string, k int) []WordCount {
	counts := map[string]int{}
	for _, w := range Tokenize(text) {
		counts[w]++
	}
	out := make([]WordCount, 0, len(counts))
	for w, c := range counts {
		out = append(out, WordCount{w, c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Word < out[j].Word
	})
	if k < len(out) {
		out = out[:k]
	}
	return out
}

// Levenshtein returns the edit distance between a and b, in runes.
func Levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

// Wrap breaks text into lines of at most width runes, on spaces.
func Wrap(text string, width int) []string {
	var lines []string
	var line []rune
	for _, w := range strings.Fields(text) {
		rw := []rune(w)
		if len(line) > 0 && len(line)+1+len(rw) > width {
			lines = append(lines, string(line))
			line = line[:0]
		}
		if len(line) > 0 {
			line = append(line, ' ')
		}
		line = append(line, rw...)
	}
	if len(line) > 0 {
		lines = append(lines, string(line))
	}
	return lines
}
