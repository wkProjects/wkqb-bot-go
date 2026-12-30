// Module 01: read an experiment, write down what it prints, then run it:
//
//	go run ./m01 shadow
package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"lab/pick"
)

func main() {
	pick.Run(map[string]func(){
		"shadow":     shadow,
		"constants":  constants,
		"zero":       zero,
		"jsonexport": jsonexport,
	})
}

// shadow: three ":=" with err on the left. How many err variables are there?
func shadow() {
	var err error
	a, err := strconv.Atoi("1")
	if a == 1 {
		b, err := strconv.Atoi("x")
		_, _ = b, err
	}
	fmt.Println(a, err)
}

// constants: which of the commented lines would compile?
func constants() {
	const limit = 30
	d := limit * time.Second

	n := 30
	// e := n * time.Second
	e := time.Duration(n) * time.Second
	fmt.Println(d, e, d == e)

	fmt.Println(time.Duration(90), 1500*time.Millisecond)

	const big = 1 << 100
	// fmt.Println(big)
	fmt.Println(big >> 98)

	var f float64 = 1 / 2
	var g float64 = 1 / 2.0
	fmt.Println(f, g)
}

// zero: no variable is ever uninitialized. What is in each of these?
func zero() {
	var (
		i  int
		s  string
		b  bool
		p  *int
		sl []int
		m  map[string]int
		st struct {
			name string
			n    int
		}
		e error
		f func()
		d time.Duration
		t time.Time
	)
	fmt.Printf("%#v | %#v | %#v | %#v | %#v | %#v\n", i, s, b, p, sl, m)
	fmt.Printf("%#v | %#v | %v | %v | %v\n", st, e, f == nil, d, t)
	fmt.Println(len(sl), len(m), m["x"], t.IsZero())
}

type exported struct {
	BotID string `json:"bot_id"`
}

type unexported struct {
	botID string `json:"bot_id"`
}

// jsonexport: the same JSON into both structs. Is there an error?
func jsonexport() {
	data := []byte(`{"bot_id": "abc"}`)
	var e exported
	var u unexported
	err1 := json.Unmarshal(data, &e)
	err2 := json.Unmarshal(data, &u)
	fmt.Printf("%+v %v\n", e, err1)
	fmt.Printf("%+v %v\n", u, err2)
}
