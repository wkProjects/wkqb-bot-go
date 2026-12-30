// Module 14: go run ./m14 <experiment>, and the test: go test ./m14 -v
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"lab/pick"
)

func main() {
	pick.Run(map[string]func(){
		"signals":   signals,
		"supervise": supervise,
		"stopwatch": stopwatch,
	})
}

// signals: press Ctrl+C while it waits, then run it again and don't.
func signals() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Println("running; press Ctrl+C, or wait 5 seconds")
	select {
	case <-ctx.Done():
		fmt.Println("\nshutting down:", ctx.Err(), "|", context.Cause(ctx))
	case <-time.After(5 * time.Second):
		fmt.Println("nobody stopped me")
	}
}

// supervise: three workers share one context. The reader fails after 100 ms. What do the others do, and when?
func supervise() {
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	start := time.Now()
	var wg sync.WaitGroup
	worker := func(name string, failAfter time.Duration) {
		wg.Go(func() {
			select {
			case <-time.After(failAfter):
				cancel(fmt.Errorf("%s: stream closed", name))
			case <-ctx.Done():
			}
			fmt.Println(name, "returns after", time.Since(start).Round(50*time.Millisecond))
		})
	}
	worker("reader", 100*time.Millisecond)
	worker("sender", time.Hour)
	worker("keepalive", time.Hour)
	wg.Wait()
	fmt.Println("session over:", context.Cause(ctx))
}

// stopwatch: the timer is stopped before it fires and started again. How long does this run?
func stopwatch() {
	start := time.Now()
	idle := time.NewTimer(200 * time.Millisecond)
	defer idle.Stop()
	chunks := time.NewTicker(80 * time.Millisecond)
	defer chunks.Stop()
	received := 0
	for {
		select {
		case <-chunks.C:
			received++
			if received == 3 {
				chunks.Stop() // the stream goes quiet
			}
			idle.Reset(200 * time.Millisecond)
		case <-idle.C:
			fmt.Println("idle after", received, "chunks,", time.Since(start).Round(20*time.Millisecond))
			return
		}
	}
}
