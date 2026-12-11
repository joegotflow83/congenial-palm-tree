// Command tally prints line, word and byte counts for files or standard
// input, like a small wc, and can list the most frequent words.
//
// Usage:
//
//	tally [-top n] [-min n] [file ...]
//
// With -min n, -top leaves out words shorter than n characters (runes), counted
// after the punctuation at either end is dropped. It changes only the word
// list, not the line, word and byte counts. The default, 0, keeps every word.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"

	"example.com/palm/tally"
)

func main() {
	top := flag.Int("top", 0, "also list the `n` most frequent words")
	minLen := flag.Int("min", 0, "with -top, leave out words shorter than `n` characters")
	flag.Parse()
	if err := run(os.Stdout, os.Stdin, flag.Args(), *top, *minLen); err != nil {
		fmt.Fprintln(os.Stderr, "tally:", err)
		os.Exit(1)
	}
}

func run(w io.Writer, stdin io.Reader, files []string, top, minLen int) error {
	if len(files) == 0 {
		return report(w, stdin, "", top, minLen)
	}
	var total tally.Stats
	for _, name := range files {
		s, err := countFile(name)
		if err != nil {
			return err
		}
		total = total.Add(s)
		printStats(w, s, name)
	}
	if len(files) > 1 {
		printStats(w, total, "total")
	}
	if top > 0 {
		for _, name := range files {
			if err := printTop(w, name, top, minLen); err != nil {
				return err
			}
		}
	}
	return nil
}

// report counts stdin. It is read once, so -top is worked out from a copy.
func report(w io.Writer, r io.Reader, name string, top, minLen int) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	s, err := tally.Count(bytes.NewReader(data))
	if err != nil {
		return err
	}
	printStats(w, s, name)
	if top <= 0 {
		return nil
	}
	words, err := tally.Top(bytes.NewReader(data), top, minLen, nil)
	if err != nil {
		return err
	}
	printWords(w, words)
	return nil
}

func countFile(name string) (tally.Stats, error) {
	f, err := os.Open(name)
	if err != nil {
		return tally.Stats{}, err
	}
	defer f.Close()
	return tally.Count(f)
}

func printTop(w io.Writer, name string, n, minLen int) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	words, err := tally.Top(f, n, minLen, nil)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%s:\n", name)
	printWords(w, words)
	return nil
}

func printStats(w io.Writer, s tally.Stats, name string) {
	if name == "" {
		fmt.Fprintf(w, "%7d %7d %7d\n", s.Lines, s.Words, s.Bytes)
		return
	}
	fmt.Fprintf(w, "%7d %7d %7d %s\n", s.Lines, s.Words, s.Bytes, name)
}

func printWords(w io.Writer, words []tally.WordCount) {
	for _, wc := range words {
		fmt.Fprintf(w, "%7d %s\n", wc.Count, wc.Word)
	}
}
