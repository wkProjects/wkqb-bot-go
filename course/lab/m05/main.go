// Module 05: go run ./m05 <experiment>
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lab/pick"
)

func main() {
	pick.Run(map[string]func(){
		"chain":  chain,
		"defers": defers,
		"panics": panics,
		"exit":   exit,
	})
}

var errNotLoggedIn = errors.New("not logged in")

type statusError struct{ code int }

func (e *statusError) Error() string { return "HTTP " + strconv.Itoa(e.code) }

func send(fail string) error {
	switch fail {
	case "login":
		return fmt.Errorf("chat.cgi: %w", errNotLoggedIn)
	case "status":
		return fmt.Errorf("chat.cgi: %w", &statusError{502})
	case "opaque":
		return fmt.Errorf("chat.cgi: %v", errNotLoggedIn)
	}
	return nil
}

// chain: one line per case. Predict the four columns, especially the last row.
func chain() {
	for _, fail := range []string{"login", "status", "opaque", ""} {
		err := fmt.Errorf("session: %w", send(fail))
		status, isStatus := errors.AsType[*statusError](err)
		fmt.Printf("%-8q %-40v same=%-5v is=%-5v as=%v %v\n",
			fail, err, err == errNotLoggedIn, errors.Is(err, errNotLoggedIn), isStatus, status)
	}
}

func double() (n int) {
	defer func() { n *= 2 }()
	n = 1
	return n + 1
}

// defers: what does double return, and in which order do the lines appear?
func defers() {
	fmt.Println(double())

	x := 1
	defer fmt.Println("deferred sees x =", x)
	x = 2
	for i := range 3 {
		defer fmt.Print("loop ", i, "; ")
	}
	fmt.Println("end of function, x =", x)
}

func second(line string) (word string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("parser bug: %v", r)
		}
	}()
	return strings.Fields(line)[1], nil
}

// panics: which lines are printed?
func panics() {
	fmt.Println(second("login anna"))
	fmt.Println(second("oops"))
	fmt.Println("still running")
	var m map[string]int
	m["x"] = 1
	fmt.Println("after the nil map")
}

// exit: is "cleanup" printed? Check the exit status with: echo $status (fish) or echo $? (zsh)
func exit() {
	defer fmt.Println("cleanup")
	fmt.Println("working")
	os.Exit(3)
}
