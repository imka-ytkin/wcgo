package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestSplitWords(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []string
	}{
		{"punctuation", "The quick, fox!", []string{"the", "quick", "fox"}},
		{"digits", "IPv6 has 128 bits", []string{"ipv6", "has", "128", "bits"}},
		{"unicode", "Café déjà vu", []string{"café", "déjà", "vu"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SplitWords(tc.input); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("SplitWords(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestCountWordsMinLength(t *testing.T) {
	counts, err := CountWords(strings.NewReader("a bb bb ccc"), 2)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"bb": 2, "ccc": 1}
	if !reflect.DeepEqual(counts, want) {
		t.Fatalf("counts = %#v, want %#v", counts, want)
	}
}

func TestTopWordsTieBreak(t *testing.T) {
	got := TopWords(map[string]int{"beta": 2, "alpha": 2, "gamma": 1}, 2)
	want := []WordCount{{Word: "alpha", Count: 2}, {Word: "beta", Count: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TopWords() = %#v, want %#v", got, want)
	}
}

func TestTopWordsLimit(t *testing.T) {
	got := TopWords(map[string]int{"a": 3, "b": 2}, 10)
	if len(got) != 2 {
		t.Fatalf("len(TopWords()) = %d, want 2", len(got))
	}
}
