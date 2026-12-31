# 14 · Lifecycles

**Go:** owning goroutines, context trees with causes, signals, timers, shutdown, `testing/synctest`
**Bot milestone:** sessions, reconnects, shutdown: the runner. After this module the bot runs.
**Python source:** `runner.py`, `__main__.py`, `tests/test_runner.py` · **Lab:** `go run ./m14` (`signals`, `supervise`, `stopwatch`) and `go test ./m14 -v`

## Warm-up

1. What is a data race, and which command finds the ones your tests trigger?
2. When do you choose a mutex, when a channel, when neither?
3. Cancelling a context: who is affected? What does `context.Cause` add?
4. Why is `http.Client.Timeout` no use for the chat stream?
5. What does a goroutine leak look like from outside, and what causes it?

## Predict, then run

- `signals`: run it and press Ctrl+C; run it again and wait. Predict both outputs.
- `supervise`: three workers, one fails after 100 ms. When does each of the others return, and what does the
  last line say?
- `stopwatch`: a 200 ms timer that is reset on each of three chunks, 80 ms apart. When does it fire?
- `go test ./m14 -v`: the test waits 65 minutes. How long does it take, what does it log, and what is "now"
  inside it?

## Concepts

### Every goroutine has an owner

Go has no structured concurrency in the language, so you build it by convention. Whoever starts a goroutine

1. can tell it to stop, through a context, and
2. waits until it has stopped, before returning itself.

A function that starts goroutines and returns while they still run has handed its caller a problem the caller
can't see. If you keep to these two points, leaks and shutdown bugs mostly don't happen.

### The bot's context tree

```
process context          ends on SIGTERM or SIGINT
└── session context      ends when the reader, the sender or the keep-alive ends
    └── request context  30 seconds per HTTP request
```

Lab `supervise` is one session in miniature. Three workers share a context. The reader fails, cancels the
context **with a cause**, and the other two return within the same instant. `wg.Wait()` returns when all three
are gone, and `context.Cause` still knows why. Compare with `_session` in `runner.py`:
`asyncio.wait(FIRST_COMPLETED)`, cancel the rest, gather. It is the same idea, written out by hand.

The package `golang.org/x/sync/errgroup` packages this pattern: a group whose context is cancelled when the
first member returns an error, and a `Wait` that returns that error. It is small and maintained by the Go
team. Whether it becomes the bot's first dependency or you keep your own dozen lines is a module 10 question.

A session can end for reasons that aren't failures. The Python `End` enum names them: quit, stop, taken over,
lost. Only "lost" leads to a new login. Treat these as ordinary return values, and keep `error` for what
actually went wrong.

### Signals

Lab `signals`. `signal.NotifyContext` gives you a context that ends when a signal arrives; in your Go version
its cause names the signal. Kubernetes sends SIGTERM when a pod is deleted, waits for the grace period (30
seconds by default), then sends SIGKILL, which no program can handle.

So shutdown has a budget. The Python bot uses it for: sending what is left in the outbox (only after `!quit`,
up to 30 seconds), logging out (up to 10), and reporting the last points and counts (about 11).

The trap: all of that happens **after** the main context has ended. Any request made with that context fails
immediately. Shutdown work needs a context of its own: `context.WithoutCancel(ctx)` keeps the values and drops
the cancellation, and a fresh timeout goes on top. Give each independent shutdown step (logout, final stats,
final points) its own bounded budget so one slow endpoint doesn't starve the others, and collect failures with
`errors.Join` if needed.

### Timers

- `time.After(d)` gives a channel that delivers once. Fine in a `select`.
- `time.NewTimer(d)` can be stopped and reset. Lab `stopwatch`: every chunk resets the timer, so it fires
  200 ms after the **last** chunk. That is an idle timeout. With your `go.mod` version, `Reset` and `Stop`
  need no extra care; advice about draining the timer's channel first is from before Go 1.23.
- `time.NewTicker(d)` delivers repeatedly and skips ticks when the receiver is slow.
- `time.AfterFunc(d, f)` calls `f` in a goroutine of its own, so `f` is concurrent code.

The stream needs exactly the stopwatch: "nothing arrived for 180 seconds" (three missed keep-alives from
Webkicks). The HTTP client has no such timeout for a body. So something must watch the reads and cancel the
session when they stop coming. A cancelled context aborts the blocked read.

### Trying again

`runner.py` has the numbers: wait 5 seconds after a lost session, double each time up to 300, start again at 5
after a session that lasted 5 minutes, give up with exit status 1 after 3 hours without a chat. Loading the
settings at start retries the same way. The waiting itself is the `sleep(ctx, d)` from module 07's lab.

Exit status is the contract with wkqb-web (module 05): 0 for `!quit`, a signal, or the account logging in
elsewhere; 1 for giving up. A bot whose account was taken over must **not** log in again, or the two sessions
throw each other out for ever.

### Testing time

Lab `TestAnHour`. Inside `synctest.Test`, the test runs in a bubble with a fake clock that starts on 1 January
2000. Time moves only when every goroutine in the bubble is blocked, and then jumps straight to the next timer.
65 minutes pass in no measurable time, and the result is the same on every run.

The condition is that goroutines block on things the bubble understands: channels, timers, mutexes, wait
groups. A goroutine blocked on a real network connection isn't counted as blocked, and time stands still. So a
runner tested this way can't talk to an `httptest` server.

That decides part of your design: let the runner depend on a small interface for "a chat I can log into, read
from and send to". The real Webkicks client satisfies it. A fake in memory does too, and with it every
scenario in `test_runner.py` (a stream that closes, a login that is refused, three hours of nothing) runs in
milliseconds. Keep one or two end-to-end tests against the fake Webkicks server in real time, for the wiring.

A bubble also refuses to end while goroutines in it are still blocked, which makes it a leak detector.

## Build

`tests/test_runner.py` is the specification. Port its scenarios as you go.

1. **One session**: log in, start reader, sender and keep-alive, end when the first of them ends or the
   process is told to stop, wait for all, and return why.
2. **The idle timeout** on the stream.
3. **Keep-alives**: every ten minutes, and at once when Webkicks warns about a timeout.
4. **The loop of sessions**: back-off, the stable-session reset, giving up.
5. **Ticks and reports**: `bot.tick` every second; counts every minute and once more at the end.
6. **Shutdown**: `!quit` (flush, log out), a signal (log out), taken over (neither). Each within its budget.
7. **`main`**: signals, settings with retry, wiring, the exit status.

Then run it against a real chat with a test account, in a chat whose users know. That first login is the
moment the course has been working towards.

## Checkpoint C: without help

Alone: no tutor, no assistant; `go doc`, the standard library source and your own code are allowed.

Write a package with one function that fetches a list of URLs: at most three at a time, one second per
request, everything cancelled as soon as one fails, the first error returned, and no goroutine left behind in
any case. Tests against `httptest` servers that are slow, failing and fine; clean under `-race`.

Then explain in the journal, from memory: how does a goroutine end, and how does its owner find out? Review
both with your tutor.

## Read

- `go doc testing/synctest`, the whole package comment.
- Go blog: [Testing concurrent code with testing/synctest](https://go.dev/blog/synctest).
- `go doc os/signal`, the section on default behaviour and on `NotifyContext`.
- Source: `golang.org/x/sync/errgroup` (one short file). Read it even if you don't use it.

## Check yourself

1. State the two duties of whoever starts a goroutine.
2. Draw the bot's context tree and say what ends each level.
3. Why does shutdown work fail if it uses the process context, and what do you use instead?
4. How does an idle timeout differ from a request timeout, and how do you build one?
5. Why can't a `synctest` test talk to a real server, and what did that do to the runner's design?
