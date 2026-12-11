// Command tally prints line, word and byte counts for files or standard
// input, like a small wc, and can list the most frequent words.
//
// Usage:
//
//	tally [-top n] [-min n] [-exclude words] [file ...]
//
// With -min n, -top leaves out words shorter than n characters (runes), counted
// after the punctuation at either end is dropped. It changes only the word
// list, not the line, word and byte counts. The default, 0, keeps every word.
//
// With -exclude words, a comma-separated list, -top leaves out the listed
// words. They are matched in lower case with punctuation at either end dropped,
// so -exclude The also leaves out "the." and "THE". Spaces around the commas are
// allowed (quote the list in a shell) and empty entries are ignored. It changes
// only the word list, and works with or without -min.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"example.com/palm/tally"
)

func main() {
	top := flag.Int("top", 0, "also list the `n` most frequent words")
	minLen := flag.Int("min", 0, "with -top, leave out words shorter than `n` characters")
	exclude := flag.String("exclude", "", "with -top, leave out the words in the comma-separated `list`")
	flag.Parse()
	if err := run(os.Stdout, os.Stdin, flag.Args(), *top, *minLen, *exclude); err != nil {
		fmt.Fprintln(os.Stderr, "tally:", err)
		os.Exit(1)
	}
}

func run(w io.Writer, stdin io.Reader, files []string, top, minLen int, exclude string) error {
	excluded := strings.Split(exclude, ",")
	if len(files) == 0 {
		return report(w, stdin, "", top, minLen, excluded)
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
			if err := printTop(w, name, top, minLen, excluded); err != nil {
				return err
			}
		}
	}
	return nil
}

// report counts stdin. It is read once, so -top is worked out from a copy.
func report(w io.Writer, r io.Reader, name string, top, minLen int, exclude []string) error {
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
	words, err := tally.Top(bytes.NewReader(data), top, minLen, exclude)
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

func printTop(w io.Writer, name string, n, minLen int, exclude []string) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	words, err := tally.Top(f, n, minLen, exclude)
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
