// Modules 11a and 11b: go run ./m11 <experiment>
package main

import (
	"fmt"
	"iter"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"lab/pick"
)

func main() {
	pick.Run(map[string]func(){
		"dispatch": dispatch,
		"generics": generics,
		"iterate":  iterate,
		"closure":  closure,
	})
}

type turtle struct {
	x, y    int
	heading int // 0 = north, then clockwise in quarter turns
}

func (t *turtle) forward(steps int) {
	dx, dy := []int{0, 1, 0, -1}, []int{1, 0, -1, 0}
	t.x += dx[t.heading] * steps
	t.y += dy[t.heading] * steps
}

func (t *turtle) right(turns int) { t.heading = (t.heading + turns) % 4 }

// A table of methods without receivers: each entry is a func(*turtle, int).
var moves = map[string]func(*turtle, int){
	"forward": (*turtle).forward,
	"right":   (*turtle).right,
}

// dispatch: where is the turtle, and what are the two types?
func dispatch() {
	t := &turtle{}
	for _, step := range strings.Split("forward 2, right 1, forward 3, jump 9, right 2, forward 1", ", ") {
		var name string
		var n int
		fmt.Sscan(step, &name, &n)
		move, ok := moves[name]
		if !ok {
			fmt.Println("unknown move:", name)
			continue
		}
		move(t, n)
	}
	fmt.Println(*t)

	bound := t.forward
	fmt.Printf("%T | %T\n", moves["forward"], bound)
}

func pickOne[T any](r *rand.Rand, items []T) T {
	return items[r.IntN(len(items))]
}

type set[T comparable] map[T]struct{}

func (s set[T]) add(v T)      { s[v] = struct{}{} }
func (s set[T]) has(v T) bool { _, ok := s[v]; return ok }

type exact interface{ int64 | float64 }
type approx interface{ ~int64 | ~float64 }

func sumExact[T exact](xs ...T) (total T) {
	for _, x := range xs {
		total += x
	}
	return total
}

func sumApprox[T approx](xs ...T) (total T) {
	for _, x := range xs {
		total += x
	}
	return total
}

// generics: which of the commented lines would compile?
func generics() {
	r := rand.New(rand.NewPCG(1, 2))
	fmt.Println(pickOne(r, []string{"Rot", "Grün", "Blau"}), pickOne(r, []int{1, 2, 3}))

	guests := set[string]{}
	guests.add("anna")
	fmt.Println(guests.has("anna"), guests.has("bert"), len(guests))
	// _ = set[[]string]{}

	fmt.Println(sumExact(1.5, 2.5), sumApprox(time.Second, 2*time.Second))
	// fmt.Println(sumExact(time.Second, 2*time.Second))
	// fmt.Println(sumApprox(1, 2.5, time.Second))
}

func countdown(from int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := from; i > 0; i-- {
			if !yield(i) {
				fmt.Print("(stopped early) ")
				return
			}
		}
	}
}

// iterate: range over numbers, functions and iterators from the standard library.
func iterate() {
	for i := range 3 {
		fmt.Print(i, " ")
	}
	fmt.Println()

	for n := range countdown(5) {
		if n == 2 {
			break
		}
		fmt.Print(n, " ")
	}
	fmt.Println()

	for part := range strings.SplitSeq("Hallo%OR%Moin%OR%Servus", "%OR%") {
		fmt.Print(part, " ")
	}
	fmt.Println()

	seen := map[string]int{"bert": 2, "anna": 1, "cem": 3}
	fmt.Println(slices.Sorted(maps.Keys(seen)), slices.Collect(countdown(3)))
}

func counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

// closure: what does a function remember?
func closure() {
	var fs []func() int
	for i := range 3 {
		fs = append(fs, func() int { return i * 10 })
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()

	next, other := counter(), counter()
	fmt.Println(next(), next(), next(), other())

	x := 1
	get := func() int { return x }
	x = 2
	fmt.Println(get())
}
