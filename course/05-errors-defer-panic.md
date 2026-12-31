# 05 · Errors, defer, panic

**Go:** errors as values, wrapping, designing error kinds, `defer`, `panic` and `recover`, exit codes
**Your code:** every `if err != nil`, `fmt.Errorf("...: %w", err)`, `defer cancel()`, `defer resp.Body.Close()`, `os.Exit(1)`
**Bot milestone:** the first Webkicks request: the session id · **Lab:** `go run ./m05` (`chain`, `defers`, `panics`, `exit`)

## Warm-up

1. `len("Grüße")`: what is it, and what does it count?
2. Which regex features does Go's `regexp` not have, and what does it guarantee in return?
3. A function appends to a slice it received. Does the caller see the new element? Why (not)?
4. Is `m[k]++` safe on a `map[string]int` when `k` isn't in it? On a nil map?
5. Value receiver or pointer receiver: which one for a method that changes a field, and what happens with the
   other?

## Predict, then run

Four experiments in `lab/m05/main.go`. `chain` prints a table; predict all four columns of all four rows,
above all the last row. After `exit`, look at the exit status (`echo $status` in fish).

## Concepts

### An error is a value

`error` is an ordinary interface with one method, `Error() string`. A function that can fail returns one as
its last result, and `nil` means it worked. There are no exceptions: nothing travels up the stack by itself,
and there is no stack trace. The `if err != nil` after every call is the control flow, written out.

At each of those `if`s you have three options, and you should always know which one you took:

1. **Handle it**: retry, use a default, log it and carry on.
2. **Return it with context**: `return fmt.Errorf("read config file: %w", err)`.
3. **Ignore it on purpose**, visibly: `_ = resp.Body.Close()`.

Your project rule says: either log an error or return it, never both, and only `main` exits. The reason:
when every level logs, one failure shows up five times, and no level knows whether it mattered. The top
decides.

| | Failure travels | Must be declared | Cleanup | "Should never happen" |
| --- | --- | --- | --- | --- |
| Go | as a return value, by hand | visible in the signature, untyped | `defer` | `panic` |
| Java | exception, by itself | checked exceptions | `finally`, try-with-resources | `RuntimeException` |
| PHP | exception (and warnings) | no | `finally` | `Error` |
| Python | exception | no | `finally`, `with` | any exception |

Go's errors are closest to Java's checked exceptions with the types removed: you can't call a failing function
without seeing that it can fail.

### Wrapping

Since nothing records where an error came from, **the chain of contexts is your stack trace**:
`session: send: chat.cgi: not logged in` reads from the outside in. Write what the function was doing
("read config file"), lower-case, without "failed to" or a full stop.

Lab `chain`:

- `%w` wraps: the new error keeps a link to the old one. `errors.Is(err, errNotLoggedIn)` follows the links
  and finds it two levels down. `err == errNotLoggedIn` doesn't, because the outer error is a different value.
  Never compare errors with `==` once wrapping is in play.
- `%v` only copies the text. The link is gone and `errors.Is` says false. Sometimes that is what you want:
  whatever you wrap with `%w` becomes something your callers can depend on.
- `errors.AsType[*statusError](err)` finds an error of a given **type** in the chain and hands it to you, with
  its fields. (Go 1.26 and later. Older code writes `var se *statusError; errors.As(err, &se)`.)
- The last row: wrapping a nil error gives a **non-nil** error that says `%!w(<nil>)`. Check before you wrap.
- **Joining several errors.** When independent steps can fail together—validating several inputs, or running
  cleanup steps on shutdown (flush, logout, final stats report)—`errors.Join(err1, err2)` combines the non-nil
  ones into a single error (or returns `nil` if all were `nil`). `fmt.Errorf("...: %w; %w", err1, err2)` also
  accepts multiple `%w` verbs. `errors.Is` and `errors.AsType` walk every branch of the resulting error tree,
  replacing Java's `addSuppressed` and Python's `ExceptionGroup`.

Python's `raise X from e` is `%w`. `except ConfigError: raise` before a broader `except` is what `errors.Is`
and `errors.AsType` replace.

### Designing error kinds

The Python bot has small exception hierarchies, and the code that catches them shows what matters:

| Python | Who cares | Carries data |
| --- | --- | --- |
| `NotLoggedIn` (a `WebkicksError`) | the outbox keeps the message, the session ends | no |
| `MessageRefused` (a `WebkicksError`) | the outbox drops the message, the session goes on | the reason |
| `StatsRefused` (a `StatsError`) | drop the counts instead of retrying | the status |
| `PointsDisabled` (a `PointsError`) | switch the points off | no |
| `ConfigError` | retry, or keep the old settings | no |

Go gives you three tools:

- A **sentinel**: `var errNotLoggedIn = errors.New("not logged in")`. One fixed value, tested with
  `errors.Is`. Right when callers only ask "is it this?".
- An **error type**: a struct with fields and an `Error()` method, found with `errors.AsType`. Right when
  callers need data, such as a status code.
- **Both**: wrap a sentinel with context, `fmt.Errorf("chat.cgi: %w: %s", errRefused, reason)`.

There is no inheritance, so "a `NotLoggedIn` is a `WebkicksError`" has no direct translation. Usually nothing
needs it: look at what each caller really tests for. Define a kind only where some caller behaves differently
because of it. Everything else is an error with good context.

### defer

`defer f()` runs `f` when the surrounding **function** returns, however it returns. It replaces `finally`,
try-with-resources and `with`.

Lab `defers` has the three rules:

1. Deferred calls run in reverse order.
2. Their **arguments** are evaluated when `defer` executes, not when the call runs: the deferred `Println`
   shows `x = 1`.
3. A deferred function can read and change **named results** after the `return` statement has set them:
   `double` returns 4. This is the legitimate use of named results, typically to report an error from a
   cleanup: `defer func() { if cerr := f.Close(); err == nil { err = cerr } }()`.

Two traps:

- `defer` is tied to the function, **not the block**. A `defer` inside a loop piles up until the function
  ends. The bot's reconnect loop will open a stream per session: each session must be its own function, so its
  cleanup runs when the session ends.
- `defer cancel()` in `loadConfig` sits inside a `case`, and still runs at the end of the function. Fine
  there, because the function returns right after.

`defer resp.Body.Close()` throws away `Close`'s error. For something you only read, that is accepted. For a
file you wrote, the error from `Close` can be the one that says your data didn't arrive.

### panic

A panic is for a bug, not for a failure: an index out of range, a nil map written, a nil pointer followed. It
unwinds the stack, runs deferred calls, and ends the program with a stack trace and **exit status 2**.

Lab `panics`: `recover()` inside a deferred function stops the unwinding, and with a named result the function
can turn the panic into an error. After that the program runs on. The second panic has nobody to catch it.

Use `recover` at very few, deliberate boundaries. The Python bot has two: `parse_line` never raises ("a parser
bug must not stop the bot"), and the runner catches whatever handling an event throws. In Go you'll decide
where those boundaries are, and you must know one more thing that module 12 demonstrates: a panic in any
goroutine ends the whole process, and only that goroutine can recover it.

By convention a function named `Must...` panics instead of returning an error (`regexp.MustCompile`).

### Exit codes

Lab `exit`: `os.Exit` ends the process at once. **Deferred calls don't run.** That is why the rule says only
`main` exits, and why Go programs keep `main` tiny:

```go
func main() {
	os.Exit(run())
}
```

All the work and all the `defer`s live in `run`. The Python bot has the same shape (`main() -> int`).

The exit code is a contract here. wkqb-web reads 0 as "stopped on purpose" and 1 as "gave up"
(`../wkqb-bot/src/wkqb/runner.py`, the docstring). A Go panic exits with 2. Find out what wkqb-web does with
a code it doesn't know.

## Build

1. **`run`.** Move the work out of `main`, so nothing but `main` calls `os.Exit`.
2. **Error kinds.** With your tutor, go through the table above and decide for each row: sentinel, type, or
   nothing special. Write the decisions into `AGENTS.md`. You can revise them when the callers exist.
3. **The session id** (`webkicks.py`: `fetch_sid`, `_take_sid`; protocol in `../wkqb-bot/docs/webkicks-protocol.md`,
   "Session"). A form POST to the chat's `/api` with `job=get_sid`. The answer is JSON with a `sid`, or JSON
   with an `error`, or sometimes XML with an error text. The error says why there is no sid. Test it against
   an `httptest` server, as you did for the config. Never against the real chat.

## Read

- Go blog: [Errors are values](https://go.dev/blog/errors-are-values) and [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors).
- Go blog: [Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover).
- Source: `go doc -src errors.Is`, and the unexported `is` below it in `errors/wrap.go`. The whole mechanism
  is a loop of a dozen lines.

## Check yourself

1. Explain `%w` versus `%v` and when you would choose `%v` on purpose.
2. Why is `if err == errNotLoggedIn` a bug waiting to happen?
3. A function opens ten streams in a loop and defers each `Close`. When are they closed? How do you fix it?
4. Where would you put `recover` in the bot, and where not? Why not everywhere?
5. What does `os.Exit` do to deferred calls, and how does `run() int` solve that?
