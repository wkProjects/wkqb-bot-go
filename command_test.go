package main

import (
	"slices"
	"testing"
)

func TestParseCommand(t *testing.T) {
	tests := []struct {
		sign     string
		text     string
		wantName string
		wantArgs []string
		wantOK   bool
	}{
		{"!", "!greet Frank", "greet", []string{"Frank"}, true},
		{"!", "hello", "", nil, false},
		{"!", "!", "", nil, false},
		{"!", "!greet", "greet", nil, true},
		{"!", "! greet Frank", "", nil, false},
		{"!", "", "", nil, false},
		{"!", "   ", "", nil, false},
		{"!", "  !greet Frank", "greet", []string{"Frank"}, true},
		{"?", "?greet", "greet", nil, true},
		{"?", "?greet Frank", "greet", []string{"Frank"}, true},
		{"?", "!greet", "", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.sign+" "+tt.text, func(t *testing.T) {
			name, args, ok := parseCommand(tt.sign, tt.text)
			if name != tt.wantName || !slices.Equal(args, tt.wantArgs) || ok != tt.wantOK {
				t.Errorf("parseCommand(%q, %q) = %q, %q, %v; want %q, %q, %v",
					tt.sign, tt.text, name, args, ok, tt.wantName, tt.wantArgs, tt.wantOK)
			}
		})
	}
}
