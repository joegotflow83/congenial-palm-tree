package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunStdin(t *testing.T) {
	var out strings.Builder
	if err := run(&out, strings.NewReader("a b a\n"), nil, 1); err != nil {
		t.Fatal(err)
	}
	want := "      1       3       6\n      2 a\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestRunFiles(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(a, []byte("one two\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("three\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := run(&out, nil, []string{a, b}, 0); err != nil {
		t.Fatal(err)
	}
	want := "      1       2       8 " + a + "\n" +
		"      1       1       6 " + b + "\n" +
		"      2       3      14 total\n"
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out.String(), want)
	}
}

func TestRunMissingFile(t *testing.T) {
	var out strings.Builder
	if err := run(&out, nil, []string{filepath.Join(t.TempDir(), "nope")}, 0); err == nil {
		t.Fatal("want an error for a missing file")
	}
}
