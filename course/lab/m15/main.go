// Module 15: go run ./m15 <experiment>
//
//	go build -gcflags=-m -o /dev/null ./m15 2>&1 | grep 'moved to heap'    what does the compiler put on the heap?
//	go build -ldflags "-X main.version=6.0.1" -o /tmp/m15 ./m15 && /tmp/m15 build    a variable set at build time
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"

	"lab/pick"
)

var version = "dev"

func main() {
	pick.Run(map[string]func(){
		"build":  build,
		"memory": memory,
		"escape": escape,
	})
}

// build: what the binary knows about itself.
func build() {
	fmt.Println("version:", version)
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}
	fmt.Println(info.GoVersion, info.Main.Path)
	for _, s := range info.Settings {
		fmt.Println(" ", s.Key, "=", s.Value)
	}
}

// memory: what the runtime uses before your program does anything.
func memory() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Println("GOMAXPROCS:", runtime.GOMAXPROCS(0), "of", runtime.NumCPU(), "CPUs")
	fmt.Println("heap in use:", m.HeapInuse/1024, "KiB; from the OS:", m.Sys/1024, "KiB")
	fmt.Println("memory limit:", debug.SetMemoryLimit(-1), "| GOMEMLIMIT =", os.Getenv("GOMEMLIMIT"))
	fmt.Println("goroutines:", runtime.NumGoroutine(), "| GC runs:", m.NumGC)
}

type point struct{ x, y int }

//go:noinline
func onStack() int {
	p := point{1, 2}
	return p.x + p.y
}

//go:noinline
func toHeap() *point {
	p := point{1, 2}
	return &p
}

// escape: both functions create a point. Which one allocates?
func escape() {
	fmt.Println(testingAllocs(func() { _ = onStack() }), testingAllocs(func() { _ = toHeap() }))
}

func testingAllocs(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range 1000 {
		f()
	}
	runtime.ReadMemStats(&after)
	return (after.Mallocs - before.Mallocs) / 1000
}
