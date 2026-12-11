package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunStdin(t *testing.T) {
	var out strings.Builder
	if err := run(&out, strings.NewReader("a b a\n"), nil, 1, 0, ""); err != nil {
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
	if err := run(&out, nil, []string{a, b}, 0, 0, ""); err != nil {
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
	if err := run(&out, nil, []string{filepath.Join(t.TempDir(), "nope")}, 0, 0, ""); err == nil {
		t.Fatal("want an error for a missing file")
	}
}

func TestRunStdinMinLen(t *testing.T) {
	var out strings.Builder
	if err := run(&out, strings.NewReader("a bb ccc ccc\n"), nil, 5, 3, ""); err != nil {
		t.Fatal(err)
	}
	want := "      1       4      13\n      2 ccc\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestRunFilesMinLen(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(a, []byte("of of tree\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("to oak\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := run(&out, nil, []string{a, b}, 5, 3, ""); err != nil {
		t.Fatal(err)
	}
	want := "      1       3      11 " + a + "\n" +
		"      1       2       7 " + b + "\n" +
		"      2       5      18 total\n" +
		a + ":\n      1 tree\n" +
		b + ":\n      1 oak\n"
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out.String(), want)
	}
}

func TestRunStdinExclude(t *testing.T) {
	var out strings.Builder
	if err := run(&out, strings.NewReader("The cat and THE. dog and\n"), nil, 5, 0, "the, And,"); err != nil {
		t.Fatal(err)
	}
	want := "      1       6      25\n      1 cat\n      1 dog\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestRunFilesExclude(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(a, []byte("the the of tree elm\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("The. oak elm\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := run(&out, nil, []string{a, b}, 5, 3, "the,elm"); err != nil {
		t.Fatal(err)
	}
	want := "      1       5      20 " + a + "\n" +
		"      1       3      13 " + b + "\n" +
		"      2       8      33 total\n" +
		a + ":\n      1 tree\n" +
		b + ":\n      1 oak\n"
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out.String(), want)
	}
}

func TestRunLongWord(t *testing.T) {
	long := strings.Repeat("x", 100000)
	path := filepath.Join(t.TempDir(), "blob.txt")
	if err := os.WriteFile(path, []byte(long), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name  string
		files []string
		want  string
	}{
		{"stdin", nil, "      0       1  100000\n      1 " + long + "\n"},
		{"file", []string{path}, "      0       1  100000 " + path + "\n" + path + ":\n      1 " + long + "\n"},
	}
	for _, tt := range tests {
		var out strings.Builder
		if err := run(&out, strings.NewReader(long), tt.files, 3, 0, ""); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		// The output is too long to print on failure.
		if out.String() != tt.want {
			t.Errorf("%s: got %d bytes of output, want %d", tt.name, out.Len(), len(tt.want))
		}
	}
}
