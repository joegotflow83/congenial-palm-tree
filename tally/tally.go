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
// punctuation is dropped, and minLen <= 0 keeps every word. Words in exclude
// are also left out before the first n are taken. Each entry has the spaces
// around it trimmed and is then compared as words are, in lower case with
// punctuation at either end dropped; only whole words match, and an entry with
// nothing left has no effect. A nil exclude leaves out nothing. n <= 0 returns
// every word that is kept.
func Top(r io.Reader, n, minLen int, exclude []string) ([]WordCount, error) {
	counts, err := countWords(r, minLen, exclude)
	if err != nil {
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

// countWords reads r to the end and counts the words that [Top] keeps. A word
// may be of any length, which rules out [bufio.Scanner] and its token limit.
func countWords(r io.Reader, minLen int, exclude []string) (map[string]int, error) {
	skip := make(map[string]bool, len(exclude))
	for _, e := range exclude {
		skip[excludeKey(e)] = true
	}
	counts := map[string]int{}
	add := func(word []byte) {
		w := normalize(string(word))
		if w != "" && !skip[w] && utf8.RuneCountInString(w) >= minLen {
			counts[w]++
		}
	}
	br := bufio.NewReader(r)
	var word []byte
	for {
		c, _, err := br.ReadRune()
		if err == io.EOF {
			add(word)
			return counts, nil
		}
		if err != nil {
			return nil, err
		}
		if unicode.IsSpace(c) {
			add(word)
			word = word[:0]
			continue
		}
		// An invalid byte arrives as U+FFFD, which ToLower would make of it anyway.
		word = utf8.AppendRune(word, c)
	}
}

// excludeKey turns an -exclude entry into the form countWords compares
// words in: spaces and punctuation trimmed from either end, in lower case.
// Entries come from the command line once, so a plain byte loop is enough.
func excludeKey(e string) string {
	b := []byte(strings.Trim(e, " \t.,;:!?\"'()"))
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// normalize returns word in the form it is counted and compared in: punctuation
// at either end dropped, then lower case.
func normalize(word string) string {
	return strings.ToLower(strings.TrimFunc(word, unicode.IsPunct))
}

// Stage 2 change B.
// Stage 2 change B, second commit.
