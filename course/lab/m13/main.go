// Module 13: go run ./m13 <experiment>, then again with the race detector: go run -race ./m13 <experiment>
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"lab/pick"
)

func main() {
	pick.Run(map[string]func(){
		"race":     race,
		"mutex":    mutex,
		"atomics":  atomics,
		"owner":    owner,
		"mapcrash": mapcrash,
		"copylock": copylock,
		"once":     once,
	})
}

const workers, rounds = 8, 100_000

// race: eight goroutines add 100,000 each. What is the total?
func race() {
	var n int
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for range rounds {
				n++
			}
		})
	}
	wg.Wait()
	fmt.Println(n, n == workers*rounds)
}

// mutex: the same, with a lock around the shared variable.
func mutex() {
	var mu sync.Mutex
	var n int
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for range rounds {
				mu.Lock()
				n++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	fmt.Println(n, n == workers*rounds)
}

// atomics: the same, with an atomic counter.
func atomics() {
	var n atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for range rounds {
				n.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println(n.Load(), n.Load() == workers*rounds)
}

// owner: the same, but only one goroutine ever touches n; the others tell it what to do.
func owner() {
	add := make(chan int)
	total := make(chan int)
	go func() {
		n := 0
		for delta := range add {
			n += delta
		}
		total <- n
	}()
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for range rounds {
				add <- 1
			}
		})
	}
	wg.Wait()
	close(add)
	n := <-total
	fmt.Println(n, n == workers*rounds)
}

// mapcrash: two goroutines write to one map. Can main recover?
func mapcrash() {
	defer func() { fmt.Println("recovered:", recover()) }()
	counts := map[int]int{}
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for i := range rounds {
				counts[i%10]++
			}
		})
	}
	wg.Wait()
	fmt.Println(len(counts))
}

type stats struct {
	mu sync.Mutex
	n  int
}

func (s stats) add() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
}

// copylock: the method locks. What is n at the end? Then ask the tools: go vet ./m13
func copylock() {
	var s stats
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for range rounds {
				s.add()
			}
		})
	}
	wg.Wait()
	fmt.Println(s.n)
}

// once: twenty goroutines need the settings. How often are they loaded?
func once() {
	var loads atomic.Int32
	settings := sync.OnceValue(func() string {
		loads.Add(1)
		time.Sleep(20 * time.Millisecond)
		return "settings"
	})
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { _ = settings() })
	}
	wg.Wait()
	fmt.Println(settings(), loads.Load())
}
