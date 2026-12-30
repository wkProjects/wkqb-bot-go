package m08

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// TestOrder: in which order do the eight log lines appear?
func TestOrder(t *testing.T) {
	t.Cleanup(func() { t.Log("cleanup 1") })
	defer t.Log("defer")
	t.Cleanup(func() { t.Log("cleanup 2") })
	for _, name := range []string{"a", "b"} {
		t.Run(name, func(t *testing.T) {
			t.Cleanup(func() { t.Log("cleanup of", name) })
			t.Log("body of", name)
		})
	}
	t.Log("end of body")
}

// TestReverse passes. Does that mean reverse is right?
func TestReverse(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", ""},
		{"a", "a"},
		{"hallo", "ollah"},
		{"wkQB 6", "6 BQkw"},
	}
	for _, tt := range tests {
		if got := reverse(tt.in); got != tt.want {
			t.Errorf("reverse(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// FuzzReverse states two properties instead of examples. Which input will the fuzzer find?
func FuzzReverse(f *testing.F) {
	f.Add("hallo")
	f.Fuzz(func(t *testing.T, s string) {
		r := reverse(s)
		if back := reverse(r); back != s {
			t.Errorf("reverse(reverse(%q)) = %q", s, back)
		}
		if utf8.ValidString(s) && !utf8.ValidString(r) {
			t.Errorf("reverse(%q) = %q, which is not valid UTF-8", s, r)
		}
	})
}

var words = strings.Fields(strings.Repeat("Den Befehl kenne ich leider nicht ", 50))

// How many allocations per call does each need? There are 300 words.
func BenchmarkJoinPlus(b *testing.B) {
	for b.Loop() {
		joinPlus(words)
	}
}

func BenchmarkJoinBuilder(b *testing.B) {
	for b.Loop() {
		joinBuilder(words)
	}
}
