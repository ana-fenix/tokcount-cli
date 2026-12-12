package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClassOf(t *testing.T) {
	cases := []struct {
		name string
		in   byte
		want TokenClass
	}{
		{"space", ' ', ClassSpace},
		{"tab", '\t', ClassSpace},
		{"word", 'a', ClassWord},
		{"underscore", '_', ClassWord},
		{"number", '7', ClassNumber},
		{"punct", ',', ClassPunct},
		{"high", 0xC3, ClassOther},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassOf(tc.in); got != tc.want {
				t.Fatalf("ClassOf(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestCountBytes(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want Stats
	}{
		{"simple", "hello, world\n42\n", Stats{Tokens: 4, Bytes: 16, Lines: 2}},
		{"no trailing newline", "abc", Stats{Tokens: 1, Bytes: 3, Lines: 1}},
		{"empty", "", Stats{Tokens: 0, Bytes: 0, Lines: 0}},
		{"punctuation split", "a+b", Stats{Tokens: 3, Bytes: 3, Lines: 1}},
		{"whitespace only", " \n\t", Stats{Tokens: 0, Bytes: 3, Lines: 2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CountBytes([]byte(tc.in))
			if got != tc.want {
				t.Fatalf("CountBytes(%q) = %+v, want %+v", tc.in, got, tc.want)
			}
		})
	}
}

func TestCountFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	if err := os.WriteFile(path, []byte("one two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := CountFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := Stats{Tokens: 2, Bytes: 8, Lines: 1}
	if got != want {
		t.Fatalf("CountFile() = %+v, want %+v", got, want)
	}
}
