// Module 02: go run ./m02 <experiment>
package main

import (
	"fmt"
	"unsafe"

	"lab/pick"
)

func main() {
	pick.Run(map[string]func(){
		"copies":    copies,
		"rangecopy": rangecopy,
		"receiver":  receiver,
		"compare":   compare,
		"nilrecv":   nilrecv,
		"size":      size,
	})
}

type point struct{ x, y int }

// copies: which assignments copy the struct, which share it?
func copies() {
	a := point{1, 2}
	b := a
	b.x = 10
	p := &a
	p.y = 20
	q := p
	q.x = 30
	fmt.Println(a, b, *p)
	fmt.Println(p == q, a == b, a == point{30, 20})
}

type player struct {
	name   string
	points int
}

// rangecopy: four ways to give a player a point. Which ones work?
func rangecopy() {
	players := []player{{"anna", 0}, {"bert", 0}}
	for _, p := range players {
		p.points++
	}
	fmt.Println(players)

	for i := range players {
		players[i].points++
	}
	fmt.Println(players)

	byName := map[string]player{"anna": {"anna", 0}}
	// byName["anna"].points++
	p := byName["anna"]
	p.points++
	fmt.Println(byName)

	pointers := map[string]*player{"anna": {"anna", 0}}
	pointers["anna"].points++
	fmt.Println(*pointers["anna"])
}

type counter struct{ n int }

func (c counter) incValue()    { c.n++ }
func (c *counter) incPointer() { c.n++ }

// receiver: c is a counter, not a *counter. What is c.n after each block?
func receiver() {
	var c counter
	c.incValue()
	c.incPointer()
	(&c).incValue()
	fmt.Println(c.n)

	inc := c.incPointer // a method value
	inc()
	inc()
	fmt.Println(c.n)

	f := (*counter).incPointer // a method expression
	f(&c)
	fmt.Println(c.n)

	fmt.Printf("%T | %T\n", inc, f)
}

type chat struct{ server, cid string }

// compare: == on structs and on pointers to them.
func compare() {
	a := chat{"https://server1.webkicks.de", "kaffee"}
	b := chat{"https://server1.webkicks.de", "kaffee"}
	pa, pb := &a, &b
	fmt.Println(a == b, pa == pb, *pa == *pb)

	seen := map[chat]int{}
	seen[a]++
	seen[b]++
	fmt.Println(len(seen), seen[a])

	// type withSlice struct{ names []string }
	// fmt.Println(withSlice{} == withSlice{})
}

type node struct {
	value int
	next  *node
}

func (n *node) length() int {
	if n == nil {
		return 0
	}
	return 1 + n.next.length()
}

// nilrecv: calling methods on nil pointers. Where exactly does it crash?
func nilrecv() {
	var list *node
	fmt.Println(list.length())
	list = &node{1, &node{2, nil}}
	fmt.Println(list.length())

	var c *counter
	fmt.Println("calling incPointer on a nil *counter")
	c.incPointer()
	fmt.Println("done")
}

// size: how many bytes is each of these?
func size() {
	type loose struct {
		flag  bool
		n     int64
		other bool
	}
	type tight struct {
		n     int64
		flag  bool
		other bool
	}
	fmt.Println(unsafe.Sizeof(loose{}), unsafe.Sizeof(tight{}), unsafe.Sizeof(struct{}{}))
	fmt.Println(unsafe.Sizeof(""), unsafe.Sizeof([]int{}), unsafe.Sizeof(map[string]int{}), unsafe.Sizeof(any(nil)))
}
