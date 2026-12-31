# 12 · Goroutines and channels

**Go:** goroutines, channels, `select`, how goroutines end, leaks
**Bot milestone:** the stream reader and the bot's event loop
**Python source:** `runner.py` (`_read`, `_ticker`) · **Lab:** `go run ./m12` (`buffered`, `deadlock`, `leak`, `closed`, `selects`, `drop`, `mainexit`, `panicgo`)

Go slowly here. For the first eleven modules your earlier languages gave you something to hold on to. PHP has
no concurrency inside a request, asyncio runs one thing at a time, and Spring hides its threads behind the
framework. From here on, predictions will fail more often. That is the method working.

## Warm-up

1. What is a context, and how does a blocking function of your own obey one?
2. Which three things make a package worth splitting off?
3. Why does the bot's core get time and randomness passed in?
4. Reading from a nil map, writing to a nil map: what happens in each case?
5. What does `defer` inside a loop do, and why does that matter for a loop that opens one stream per session?

## Predict, then run

Eight experiments in `lab/m12/main.go`. Predict each in writing, including the ones that crash: what message,
and what exit status? For `leak`, predict the number.

## Concepts

### Goroutines

`go f()` starts `f` as a goroutine: a function that runs concurrently with the rest. The Go runtime schedules
many goroutines onto a few operating system threads. A goroutine starts with a stack of a few kilobytes that
grows as needed, so a hundred thousand of them are unremarkable.

What a goroutine does **not** have is as important:

- no identifier and no handle: `go f()` returns nothing,
- no result: whatever `f` returns is dropped,
- no way to be stopped from outside,
- no parent: nothing waits for it unless you write that.

Lab `mainexit`: when `main` returns, the process ends, and goroutines still running are simply gone. Lab
`panicgo`: a panic in a goroutine that nobody recovers **in that goroutine** ends the whole process; `main`'s
`recover` doesn't see it.

**Blocking is normal.** `client.Do(req)` blocks its goroutine until the answer is there. The runtime parks the
goroutine and uses the thread for others. There is no `async`, no `await`, and so no split of the world into
two kinds of functions. Code reads from top to bottom.

| | Unit | Switches | Runs in parallel | Shared memory |
| --- | --- | --- | --- | --- |
| Go | goroutine | anywhere | yes, on all cores | yes: every shared variable is your problem |
| Python asyncio | task | only at `await` | no | safe between two `await`s |
| Java | thread; virtual thread since 21 | anywhere | yes | yes; `synchronized`, `java.util.concurrent` |
| PHP | process per request | not at all | separate processes | nothing shared |

Compare the second row closely, because the Python bot lives there. Between two `await`s nothing else runs,
so `bot.py` can change its dicts freely. In Go that guarantee is gone the moment two goroutines touch the same
variable. Module 13 is about that. This module is about the alternative: goroutines that **don't** share, and
talk instead.

### Channels

A channel carries values of one type between goroutines. `ch <- v` sends, `v := <-ch` receives.

Lab `buffered`. An **unbuffered** channel (`make(chan int)`) is a meeting: a send waits until a receiver takes
the value. Nothing got through before the receiver started. A **buffered** one (`make(chan int, 2)`) is a
queue: sends succeed until it is full, then wait.

Lab `closed`:

- `close(ch)` says "no more values". Only the sending side should close, and only once.
- Receiving from a closed channel never blocks: first the buffered values, then zero values with `ok ==
  false`. `for v := range ch` ends on close.
- Closing is a **broadcast**: every goroutine waiting on the channel wakes up. This is how `ctx.Done()` works.
- Sending on a closed channel panics.

A function's signature can restrict a channel to one direction: `chan<- event` to send only, `<-chan event`
to receive only. Use that; it documents who does what.

### select

`select` waits for several channel operations and runs the first that is possible. If several are ready, it
picks at random.

Lab `selects`: three cases in one loop. The nil channel's case never fires, because a nil channel blocks for
ever. That is a tool: set a channel variable to nil to switch its case off.

Lab `drop`: with `default`, a `select` never waits. A send that takes the `default` branch when the queue is
full is a bounded queue that drops, which is what the Python outbox does at twenty waiting messages.

Every `select` that can wait a long time should have a `case <-ctx.Done()`.

### How does it end?

Lab `deadlock`: the runtime notices when **every** goroutine is asleep and ends the program with a fatal error.
That is the only case it notices.

Lab `leak`: `first` asks three servers and returns the first answer. The other two goroutines then wait to
send on a channel nobody reads, for ever. A hundred calls leave two hundred goroutines behind. Nothing crashes
and no test fails. The program just grows. Two fixes: give the channel room for all three answers, or give the
goroutines a context to give up on.

Hence the rule for the rest of the course: **never start a goroutine without knowing how it ends.** Before you
type `go`, answer: what makes it return, and who waits for it?

### Share by communicating

The Go saying: "Don't communicate by sharing memory; share memory by communicating." One goroutine owns some
data. Others send it messages. Because only the owner touches the data, there is nothing to lock.

The bot's core fits this exactly. Everything in modules 11a and 11b assumes one caller at a time, as in
asyncio. So let one goroutine own the bot and feed it through channels: events from the stream, ticks from a
timer. Inside that goroutine the core stays as single-threaded as it was in Python.

Watch the one place where an owner goroutine differs from `asyncio`. In Python, `await self._reload()` yields
to the event loop, so `_ticker` and `_read` keep running while the HTTP call takes up to thirty seconds. In
Go, if the owner goroutine calls a synchronous `fetchConfig(ctx)` directly inside its `select` loop, **nothing
reads its channels until the call returns**: ticks, game countdowns and chat events all stall. The Go idiom is
to keep blocking I/O out of the owner loop: launch a short-lived worker goroutine (given only immutable inputs
and a `ctx`, touching no bot state) that sends a completion value (`reloadDone{cfg, err}`) back onto a channel
in the owner's `select`, where the owner updates its state safely.

The saying has limits. For plain shared state such as a counter or a cache, a mutex is simpler. Module 13
draws the line.

### The Python bot's tasks

| Python (`runner.py`) | What it does | When it ends |
| --- | --- | --- |
| `_read` | reads the stream, parses lines, calls `bot.handle` | the stream ends or fails |
| `outbox.run` | sends queued lines with pauses | not logged in, or cancelled |
| `_keep_alive` | a request every ten minutes | cancelled |
| `_ticker` | calls `bot.tick` every second | cancelled |
| `_stats` | reports counts every minute, and once at the end | after the last report |
| `_background(keep_alive)` | one extra keep-alive after a timeout warning | when done |
| `bot._report` | reports points after a game | when done |
| signal handlers | set the stop event | never |

## Spot the bug

If `ctx` is cancelled while `fetch` is still running, what happens to the goroutine?

```go
func fetchWithCancel(ctx context.Context, url string) ([]byte, error) {
	ch := make(chan []byte)
	go func() {
		data, _ := fetch(url)
		ch <- data
	}()
	select {
	case data := <-ch:
		return data, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
```

## Build

**First on paper.** Draw the goroutines of your bot as boxes, the channels between them as arrows, and next
to each box how it ends. Put it into the journal and go through it with your tutor before writing code.
Questions the drawing must answer:

- Who owns the bot's state?
- How does a parsed event get to the bot? What happens when the bot is busy and events keep coming: how big
  is the buffer, and what does a full one mean for the stream?
- `!reload` can take up to thirty seconds. What happens to events and ticks meanwhile, in your design? What
  happens in Python?
- What does the reader do when the stream ends, and how does everyone else learn why it ended?

Then build:

1. **The reader**: a goroutine that turns the stream into events on a channel. It ends at the end of the
   stream, on an error, or when its context is done, and it reports which. Test with `io.Pipe`: your test
   writes lines in, events come out.
2. **The event loop**: one goroutine that owns the bot, with a `select` over events, ticks and `ctx.Done()`.
3. **A leak check** in tests that start goroutines: count with `runtime.NumGoroutine()` before and after, or
   discuss a dependency that does it.

The outbox waits for module 13, sessions and shutdown for module 14.

## Read

- Effective Go: [Concurrency](https://go.dev/doc/effective_go#concurrency).
- Go blog: [Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines).
- Rob Pike's talk "Concurrency is not parallelism" (slides at [go.dev/talks](https://go.dev/talks/2012/waza.slide)).
- Source: `time/sleep.go`, `After` and `Tick`. Channels as an API.

## Check yourself

1. List what a goroutine doesn't have, and what each absence forces you to write yourself.
2. Unbuffered and buffered channel: what does a send wait for in each?
3. How can a goroutine leak without any error, and how do you prevent it?
4. Why is closing a channel a good way to tell many goroutines to stop?
5. The Python bot never locks anything. Why was that safe there, and what gives you the same safety in Go?
