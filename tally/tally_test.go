package tally

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func TestCount(t *testing.T) {
	tests := []struct {
		in   string
		want Stats
	}{
		{"", Stats{}},
		{"one\n", Stats{Lines: 1, Words: 1, Bytes: 4}},
		{"one two\nthree", Stats{Lines: 1, Words: 3, Bytes: 13}},
		{"  spaced   out  \n\n", Stats{Lines: 2, Words: 2, Bytes: 18}},
		{"héllo wörld\n", Stats{Lines: 1, Words: 2, Bytes: 14}},
	}
	for _, tt := range tests {
		got, err := Count(strings.NewReader(tt.in))
		if err != nil {
			t.Fatalf("Count(%q): %v", tt.in, err)
		}
		if got != tt.want {
			t.Errorf("Count(%q) = %+v, want %+v", tt.in, got, tt.want)
		}
	}
}

func TestAdd(t *testing.T) {
	got := Stats{1, 2, 3}.Add(Stats{10, 20, 30})
	if want := (Stats{11, 22, 33}); got != want {
		t.Errorf("Add = %+v, want %+v", got, want)
	}
}

func TestTop(t *testing.T) {
	in := "The cat saw the dog. The dog ran; a cat sat."
	got, err := Top(strings.NewReader(in), 3, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []WordCount{{"the", 3}, {"cat", 2}, {"dog", 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Top = %v, want %v", got, want)
	}
}

func TestTopAll(t *testing.T) {
	got, err := Top(strings.NewReader("b a b"), 0, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []WordCount{{"b", 2}, {"a", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Top = %v, want %v", got, want)
	}
}

func TestTopMinLen(t *testing.T) {
	tests := []struct {
		name      string
		in        string
		n, minLen int
		want      []WordCount
	}{
		{"short words left out", "a an the the", 0, 3, []WordCount{{"the", 2}}},
		{"length in runes", "né né été", 0, 3, []WordCount{{"été", 1}}},
		{"length after trim", "(of), (cat),", 0, 3, []WordCount{{"cat", 1}}},
		{"filtered before cut", "a a a to to cat dog", 2, 3, []WordCount{{"cat", 1}, {"dog", 1}}},
		{"negative keeps all", "b a b", 0, -1, []WordCount{{"b", 2}, {"a", 1}}},
	}
	for _, tt := range tests {
		got, err := Top(strings.NewReader(tt.in), tt.n, tt.minLen, nil)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Top(%q, %d, %d) = %v, want %v", tt.name, tt.in, tt.n, tt.minLen, got, tt.want)
		}
	}
}

func TestTopExclude(t *testing.T) {
	tests := []struct {
		name      string
		in        string
		n, minLen int
		exclude   []string
		want      []WordCount
	}{
		{"entries normalized", "The the THE. then and", 0, 0, []string{" The ", "", "AND,"}, []WordCount{{"then", 1}}},
		{"excluded before cut", "a a a b b c", 2, 0, []string{"a"}, []WordCount{{"b", 2}, {"c", 1}}},
		{"with minLen", "to to oak elm", 0, 3, []string{"elm"}, []WordCount{{"oak", 1}}},
		{"non-ASCII entry", "über ÜBER cat", 0, 0, []string{"Über"}, []WordCount{{"cat", 1}}},
		{"bracketed entry", "the cat", 0, 0, []string{"[the]"}, []WordCount{{"cat", 1}}},
		{"entry with trailing dash", "the cat", 0, 0, []string{"the-"}, []WordCount{{"cat", 1}}},
	}
	for _, tt := range tests {
		got, err := Top(strings.NewReader(tt.in), tt.n, tt.minLen, tt.exclude)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Top(%q, %d, %d, %q) = %v, want %v", tt.name, tt.in, tt.n, tt.minLen, tt.exclude, got, tt.want)
		}
	}
}

func TestTopLongWord(t *testing.T) {
	long := strings.Repeat("x", 5<<20)
	tests := []struct {
		name string
		in   string
		want []WordCount
	}{
		{"once", "b b " + long + " a", []WordCount{{"b", 2}, {"a", 1}, {long, 1}}},
		{"twice", "z " + long + " b b " + long, []WordCount{{"b", 2}, {long, 2}, {"z", 1}}},
	}
	for _, tt := range tests {
		got, err := Top(strings.NewReader(tt.in), 0, 0, nil)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		// The words are too long to print on failure.
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Top returned %d words, not the %d wanted with their counts", tt.name, len(got), len(tt.want))
		}
	}
}

func TestTopSplitting(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []WordCount
	}{
		{"non-ASCII spaces", "a\u00a0b\u3000a", []WordCount{{"a", 2}, {"b", 1}}},
		{"no final newline", "a\nlast", []WordCount{{"a", 1}, {"last", 1}}},
		{"invalid UTF-8", "a\xffb", []WordCount{{"a\ufffdb", 1}}},
		{"truncated rune at end", "a \xe3\x80", []WordCount{{"a", 1}, {"\ufffd\ufffd", 1}}},
	}
	for _, tt := range tests {
		got, err := Top(strings.NewReader(tt.in), 0, 0, nil)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Top(%q) = %q, want %q", tt.name, tt.in, got, tt.want)
		}
	}
}

func TestTopReadError(t *testing.T) {
	want := errors.New("boom")
	if _, err := Top(iotest.ErrReader(want), 0, 0, nil); !errors.Is(err, want) {
		t.Errorf("Top error = %v, want %v", err, want)
	}
}
