// Module 12: go run ./m12 <experiment>
package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"time"

	"lab/pick"
)

func main() {
	pick.Run(map[string]func(){
		"buffered": buffered,
		"deadlock": deadlock,
		"leak":     leak,
		"closed":   closed,
		"selects":  selects,
		"drop":     drop,
		"mainexit": mainexit,
		"panicgo":  panicgo,
	})
}

// buffered: a goroutine sends five numbers; nobody receives for 100 ms. How many sends are through by then?
func buffered() {
	for _, size := range []int{0, 2} {
		ch := make(chan int, size)
		var sent atomic.Int32 // a counter that is safe to share: module 13
		go func() {
			for i := range 5 {
				ch <- i
				sent.Add(1)
			}
			close(ch)
		}()
		time.Sleep(100 * time.Millisecond)
		fmt.Println("buffer", size, "sent:", sent.Load())
		for range ch {
		}
	}
}

// deadlock: no other goroutine exists. What happens at the send?
func deadlock() {
	ch := make(chan int)
	ch <- 1
	fmt.Println("sent")
}

// first asks three servers and returns the fastest answer.
func first() string {
	answers := make(chan string)
	for _, server := range []string{"server1", "server2", "server3"} {
		go func() {
			time.Sleep(10 * time.Millisecond)
			answers <- server
		}()
	}
	return <-answers
}

// leak: first is called 100 times. How many goroutines exist afterwards?
func leak() {
	for range 100 {
		first()
	}
	time.Sleep(100 * time.Millisecond)
	fmt.Println(runtime.NumGoroutine())
}

// closed: receiving from, ranging over, and sending on a closed channel.
func closed() {
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	close(ch)
	for range 3 {
		v, ok := <-ch
		fmt.Print(v, " ", ok, " | ")
	}
	fmt.Println()

	done := make(chan struct{})
	var saw atomic.Int32
	for range 3 {
		go func() {
			<-done
			saw.Add(1)
		}()
	}
	close(done)
	time.Sleep(50 * time.Millisecond)
	fmt.Println("goroutines that saw done:", saw.Load())

	defer func() { fmt.Println("recovered:", recover()) }()
	ch <- 3
}

// selects: one loop, three channels. One of them is nil.
func selects() {
	var never chan int
	ticks := time.NewTicker(50 * time.Millisecond)
	defer ticks.Stop()
	timeout := time.After(180 * time.Millisecond)
	for {
		select {
		case <-never:
			fmt.Println("from the nil channel")
		case <-ticks.C:
			fmt.Println("tick")
		case <-timeout:
			fmt.Println("timeout")
			return
		}
	}
}

// drop: a send that never waits.
func drop() {
	queue := make(chan string, 2)
	for _, message := range []string{"a", "b", "c", "d"} {
		select {
		case queue <- message:
			fmt.Println("queued", message)
		default:
			fmt.Println("full, dropped", message)
		}
	}
	fmt.Println(len(queue), cap(queue))
}

// mainexit: is the second line printed?
func mainexit() {
	go func() {
		time.Sleep(50 * time.Millisecond)
		fmt.Println("background work finished")
	}()
	fmt.Println("main returns")
}

// panicgo: main is ready to recover. Does that save the program?
func panicgo() {
	defer func() { fmt.Println("recovered in main:", recover()) }()
	go func() {
		var m map[string]int
		m["x"] = 1
	}()
	time.Sleep(100 * time.Millisecond)
	fmt.Println("main is still alive")
}
