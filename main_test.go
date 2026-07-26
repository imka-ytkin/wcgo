package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseArgsDefaults(t *testing.T) {
	opts, err := parseArgs([]string{"input.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.path != "input.txt" || opts.top != 10 || opts.minLength != 0 || opts.help {
		t.Fatalf("unexpected options: %#v", opts)
	}
}

func TestParseArgsOptions(t *testing.T) {
	opts, err := parseArgs([]string{"--top=3", "--min-length", "2", "input.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.path != "input.txt" || opts.top != 3 || opts.minLength != 2 {
		t.Fatalf("unexpected options: %#v", opts)
	}
}

func TestParseArgsErrors(t *testing.T) {
	cases := [][]string{
		{},
		{"--top", "0", "x"},
		{"--top", "abc", "x"},
		{"--unknown", "x"},
		{"a", "b"},
	}
	for _, args := range cases {
		if _, err := parseArgs(args); err == nil {
			t.Fatalf("parseArgs(%v) returned no error", args)
		}
	}
}

func TestRunHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--help"}, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "Usage: wcgo") {
		t.Fatalf("help code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
}

func TestRunCountsFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	if err := os.WriteFile(path, []byte("go go test\nGo CLI\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := run([]string{path, "--top", "2"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("run code=%d err=%q", code, errOut.String())
	}
	want := "3\tgo\n1\tcli\n"
	if out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}
