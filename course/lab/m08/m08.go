// Package m08 holds module 08's experiments, which are tests:
//
//	go test ./m08 -run TestOrder -v
//	go test ./m08 -fuzz FuzzReverse -fuzztime 10s
//	go test ./m08 -run '^$' -bench . -benchmem
package m08

import (
	"slices"
	"strings"
)

// reverse returns s backwards.
func reverse(s string) string {
	b := []byte(s)
	slices.Reverse(b)
	return string(b)
}

func joinPlus(words []string) string {
	s := ""
	for _, w := range words {
		s += w + " "
	}
	return s
}

func joinBuilder(words []string) string {
	var b strings.Builder
	for _, w := range words {
		b.WriteString(w)
		b.WriteByte(' ')
	}
	return b.String()
}
