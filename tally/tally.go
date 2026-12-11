// Package tally counts lines, words and bytes in text, and finds the most
// frequent words.
package tally

import (
	"bufio"
	"io"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Stats holds the counts for one input.
type Stats struct {
	Lines int
	Words int
	Bytes int
}

// Add returns the sum of s and o.
func (s Stats) Add(o Stats) Stats {
	return Stats{Lines: s.Lines + o.Lines, Words: s.Words + o.Words, Bytes: s.Bytes + o.Bytes}
}

// Count reads r to the end and counts its lines, words and bytes. A line is
// counted for every newline, as wc does, so a last line without one is not
// counted.
func Count(r io.Reader) (Stats, error) {
	var s Stats
	br := bufio.NewReader(r)
	inWord := false
	for {
		c, size, err := br.ReadRune()
		if err == io.EOF {
			return s, nil
		}
		if err != nil {
			return s, err
		}
		s.Bytes += size
		if c == '\n' {
			s.Lines++
		}
		if unicode.IsSpace(c) {
			inWord = false
			continue
		}
		if !inWord {
			s.Words++
			inWord = true
		}
	}
}

// WordCount is one word and how often it appears.
type WordCount struct {
	Word  string
	Count int
}

// Top returns the n most frequent words in r, most frequent first, with ties
// in alphabetical order. Words are compared in lower case, and punctuation at
// either end of a word is dropped. Words shorter than minLen are left out
// before the first n are taken; length is counted in runes after the
// punctuation is dropped, and minLen <= 0 keeps every word. n <= 0 returns
// every word that is kept.
func Top(r io.Reader, n, minLen int) ([]WordCount, error) {
	counts := map[string]int{}
	sc := bufio.NewScanner(r)
	sc.Split(bufio.ScanWords)
	for sc.Scan() {
		w := strings.ToLower(strings.TrimFunc(sc.Text(), unicode.IsPunct))
		if w != "" && utf8.RuneCountInString(w) >= minLen {
			counts[w]++
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	out := make([]WordCount, 0, len(counts))
	for w, c := range counts {
		out = append(out, WordCount{Word: w, Count: c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Word < out[j].Word
	})
	if n > 0 && n < len(out) {
		out = out[:n]
	}
	return out, nil
}

// Stage 2 change B.
// Stage 2 change B, second commit.
