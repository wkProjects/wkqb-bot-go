# 13 · Shared state

**Go:** data races, the race detector, `sync.Mutex`, atomics, confinement, mutex or channel
**Bot milestone:** the outbox
**Python source:** `outbox.py` · **Lab:** `go run ./m13` and `go run -race ./m13` (`race`, `mutex`, `atomics`, `owner`, `mapcrash`, `copylock`, `once`)

## Warm-up

1. What must you know before you type `go`?
2. What happens on receive from a closed channel? On send? On a nil channel?
3. What does `select` do when two cases are ready? What does `default` change?
4. Why can't a struct that contains a slice be compared with `==`, and how do tests compare it?
5. What is the difference between `errors.Is` and `errors.AsType`?

## Predict, then run

Seven experiments in `lab/m13/main.go`.

- `race`: eight goroutines add 100,000 each. Predict the total. Run it three times. Then run it with `-race`.
- `mutex`, `atomics`, `owner`: three repairs. Predict which is fastest and which slowest, then time them.
- `mapcrash`: `main` is ready to recover. Does it?
- `copylock`: the method locks. Predict `n`. Then run `go vet ./m13`.

## Concepts

### A data race

Two goroutines access the same variable at the same time, at least one of them writes, and nothing
coordinates them. That is a data race, and its result is **undefined**.

Lab `race` loses a large part of its increments, a different number each run. `n++` is three steps (read, add, write), and two goroutines that read
the same value both write back the same result. But lost updates are the mild form. A slice, a string and an
interface are several words; a reader can see half of one write and half of another, and then the program
follows a pointer that never existed.

Lab `mapcrash`: maps check for this themselves. A concurrent write ends the process with a fatal error that
`recover` can't catch.

The deeper rule is Go's memory model: without a synchronisation point between them, one goroutine is not
guaranteed to see what another wrote, ever. Synchronisation points are channel operations, mutex locks, atomic
operations, and starting or waiting for a goroutine. If you find yourself reasoning that some unprotected
access is "probably fine", it isn't.

### The race detector

`go test -race`, `go run -race`, `go build -race`. The program is instrumented and reports two accesses to the
same memory without coordination, with both stack traces.

It finds races that **happen** during that run. It doesn't prove there are none: a path no test takes isn't
checked. So tests must exercise the concurrent paths, and `-race` belongs in every test run from now on,
locally and in CI. It costs several times the CPU and memory, which is fine for tests. On Linux it needs cgo
and a C compiler, which your machine has.

### The tools

**`sync.Mutex`.** Lab `mutex`. `Lock`, `Unlock`, usually with `defer`. Its zero value is ready. Conventions
that prevent most mistakes:

```go
type outbox struct {
	mu    sync.Mutex // protects the fields below
	queue []queued
	paced bool
}
```

- The mutex sits directly above what it protects, and a comment says so.
- Hold it briefly. Never across I/O, a channel operation or a call into code you don't control.
- It is **not reentrant**. A method that holds the lock and calls another method that takes it blocks for
  ever. Java's `synchronized` allows this; Go doesn't. Split into methods that lock and unexported helpers
  that expect the lock to be held.
- A struct with a mutex must not be copied. Lab `copylock`: the value receiver copies the struct, each call
  locks its own copy, `n` stays 0, and `go vet` says "passes lock by value". Use pointer receivers.

**Atomics.** Lab `atomics`. `atomic.Int64`, `atomic.Bool`, `atomic.Pointer[T]` are single values with safe
`Load`, `Store`, `Add`. Right for one independent value, such as a flag or a counter. Wrong as soon as two
values must change together. `atomic.Pointer[config]` is a neat fit for settings: `!reload` builds a complete
new config and swaps the pointer, and readers see the old one or the new one, never a mixture. Go has no
`volatile`; this is its replacement.

**`sync.WaitGroup`** waits for goroutines (`wg.Go(f)`, then `wg.Wait()`). **`sync.Once`** and `OnceValue` run
something exactly once (lab `once`). `sync.RWMutex` and `sync.Map` exist; reach for them only after measuring.

### Mutex or channel

Lab `owner` solves the counter with a goroutine that owns it. Correct, and by far the slowest, because every
increment is a hand-over between goroutines. All three repairs are right. Choose by what the code is doing:

- **Channel** when data or work is handed from one goroutine to another, or when something should wait for an
  event.
- **Mutex** when several goroutines read and update the same state.
- **Nothing** when you can arrange that only one goroutine ever touches the state. This is the best
  synchronisation, and the bot's core has it since module 12.

Data that never changes after it is created can be shared freely. Go can't enforce that (there is no `final`,
and a slice inside a "constant" struct is still writable), so it is a discipline: build it, publish it, never
touch it again.

### Waking and waiting: why channels usually beat `sync.Cond`

Coming from Java's `wait()`/`notifyAll()` or `Condition`, you might look for `sync.Cond` when a goroutine
needs to sleep until a mutex-protected queue changes. Go has `sync.Cond`, and most Go code avoids it for one
reason: `cond.Wait()` **cannot sit inside a `select`**, so waiting on both a condition and `ctx.Done()` is
clumsy (it needs `context.AfterFunc(ctx, cond.Broadcast)` to wake waiters on cancellation).

Two small channel patterns pair with a `sync.Mutex` and compose directly with `select` and `ctx.Done()`:

- **A 1-buffered poke channel** (`poke := make(chan struct{}, 1)`): after adding to the queue under the lock,
  nudge a sleeping reader without blocking via `select { case poke <- struct{}{}: default: }`.
- **A closed-channel broadcast** (a `drained chan struct{}` field protected by the mutex, closed when the last
  item leaves, and replaced with a fresh open channel when an item enters an empty queue): callers read the
  channel reference under the lock, unlock, and `select` on `<-drained` and `<-ctx.Done()`.

Java knows all of this under other names, and adds reentrant locks and thread-locals, which Go has not.
Python's interpreter lock hid most of it from you. PHP never had it.

## Spot the bug

Two concurrency bugs—one freezes on the very first call, one stalls every caller across the network:

```go
type cache struct {
	mu    sync.Mutex
	token string
}

func (c *cache) Size() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.token)
}

func (c *cache) Refresh(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Size() == 0 {
		tok, err := fetchToken(ctx)
		if err != nil {
			return err
		}
		c.token = tok
	}
	return nil
}
```

## Build

**The inventory first.** Take the drawing from module 12 and list every piece of state that more than one
goroutine touches. For each, decide: confine it, lock it, make it atomic, or pass it over a channel. Likely
candidates:

| State | Written by | Read by |
| --- | --- | --- |
| the outbox queue | the bot (new lines) | the sender; the runner when flushing |
| `paced` | the bot, when it learns whether it is a chat admin | the sender |
| message counts | the bot; the sender, for each line that went out | the stats reporter |
| "last time the stream delivered anything" | the reader | the stats reporter, the give-up check |
| the settings | `!reload` | everything |
| the session id | a new login | the sender, the keep-alive |

Write the table with your decisions into the journal. This table is the design.

**Then the outbox** (`outbox.py`). Its rules, which your tutor will state exactly: lines wait in order; at
most twenty wait, more are dropped; a line that waited over a minute is dropped; between two sends there are
2.5 seconds unless the bot is a chat admin; a failed send with "not logged in" ends the sender but **keeps**
the line for the next session; other failures drop it; somebody can wait until it is empty.

This is a real design problem and the Python version doesn't translate line by line. It uses two asyncio
events, `_waiting` and `_empty`. Think about what replaces each: how does the sender sleep while there is
nothing to send, and wake up when there is? How does "wait until empty" work? Try your own design before
asking for hints. Getting stuck here teaches more than any other step in this module.

Tests run with `-race`. Tests about the pauses will either inject time or use `testing/synctest`; read ahead in
module 14 if you want the second.

## Read

- [The Go Memory Model](https://go.dev/ref/mem). Read the introduction and the advice section. The rest is
  reference.
- Go blog: [Introducing the Go Race Detector](https://go.dev/blog/race-detector).
- Go wiki: [Use a sync.Mutex or a channel?](https://go.dev/wiki/MutexOrChannel)
- Source: `sync/once.go`. A short file, with a comment explaining why the obvious implementation is wrong.

## Check yourself

1. Define a data race in one sentence. Why is "the count is a bit off" the least of its problems?
2. What does the race detector find, and what can't it find?
3. Why does a mutex in a struct force pointer receivers?
4. Go's mutex isn't reentrant. How do you structure methods so that doesn't hurt?
5. For three pieces of state in your inventory, say which tool you chose and why not the other two.
