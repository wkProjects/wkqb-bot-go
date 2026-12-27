package main

import "fmt"

func main() {
	name, args, ok := parseCommand("!greet Frank")
	fmt.Println(name, args, ok)
}
