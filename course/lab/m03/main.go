// Module 03: go run ./m03 <experiment>
package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"lab/pick"
)

func main() {
	pick.Run(map[string]func(){
		"append":   appendAlias,
		"pass":     pass,
		"nilslice": nilslice,
		"maps":     mapRules,
	})
}

// appendAlias: a and b start on the same array. When do they part?
func appendAlias() {
	a := []int{1, 2, 3, 4}
	b := a[:2]
	fmt.Println(len(b), cap(b))

	b = append(b, 99)
	fmt.Println(a, b)

	b = append(b, 100, 101)
	b[0] = -1
	fmt.Println(a, b)

	c := a[:2:2]
	c = append(c, 7)
	fmt.Println(a, c)
}

func add(s []string, v string) {
	s[0] = "changed"
	s = append(s, v)
}

// pass: what does the caller see of what add did?
func pass() {
	s := make([]string, 1, 4)
	s[0] = "first"
	add(s, "second")
	fmt.Println(s, len(s))
	fmt.Println(s[:2])
}

// nilslice: c is what your parseCommand returns as args for "!greet".
func nilslice() {
	var a []string
	b := []string{}
	c := strings.Fields("!greet")[1:]
	fmt.Println(a == nil, b == nil, c == nil)
	fmt.Println(len(a), len(b), len(c), slices.Equal(a, c))

	a = append(a, "works")
	ja, _ := json.Marshal([]string(nil))
	jb, _ := json.Marshal([]string{})
	fmt.Println(a, string(ja), string(jb))
}

// mapRules: order, missing keys, and the nil map.
func mapRules() {
	counts := map[string]int{}
	for _, kind := range []string{"quiz", "ki", "quiz", "other", "login", "own"} {
		counts[kind]++
	}
	for range 3 {
		for kind := range counts {
			fmt.Print(kind, " ")
		}
		fmt.Println()
	}
	fmt.Println(slices.Sorted(maps.Keys(counts)))

	n, ok := counts["missing"]
	fmt.Println(n, ok, len(counts))

	var unset map[string]int
	fmt.Println(unset["x"], len(unset))
	defer func() { fmt.Println("recovered:", recover()) }()
	unset["x"] = 1
}
