package tally

import (
	"reflect"
	"strings"
	"testing"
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
	got, err := Top(strings.NewReader(in), 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []WordCount{{"the", 3}, {"cat", 2}, {"dog", 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Top = %v, want %v", got, want)
	}
}

func TestTopAll(t *testing.T) {
	got, err := Top(strings.NewReader("b a b"), 0)
	if err != nil {
		t.Fatal(err)
	}
	want := []WordCount{{"b", 2}, {"a", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Top = %v, want %v", got, want)
	}
}
