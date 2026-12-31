# 07 · context, net/http, time

**Go:** what a context is and where it applies, the HTTP client from the inside, time and clocks
**Your code:** `loadConfig(ctx, ...)`, `context.WithTimeout`, `http.NewRequestWithContext`, `http.DefaultClient.Do`, `30*time.Second`
**Bot milestone:** the whole Webkicks client · **Lab:** `go run ./m07` (`timeout`, `tree`, `sleep`, `status`, `clock`)

## Warm-up

1. A function returns `error`, and returns a nil `*parseError` variable. Is the result `== nil`? Why?
2. `hangman` embeds `game` and both have `timeout`. `game.tick` calls `timeout`. Which one runs for a hangman?
3. What does wrapping a nil error with `fmt.Errorf("x: %w", err)` give you?
4. Why can't `os.Exit` be called deep inside the program without consequences?
5. Two slices share an array. What decides whether `append` to one of them changes the other?

## Predict, then run

Five experiments in `lab/m07/main.go`. In `timeout`, predict what the *server* prints as well. `sleep`
contains no HTTP at all; that is its point. In `clock`, work out the times before you run it.

## Concepts

### What a context is for

You asked what a context is for HTTP, and whether it applies elsewhere. It isn't an HTTP thing at all. HTTP is
just where you met it.

The problem it solves: in Go, calls **block**. There is no `await`, and there is no way to interrupt or kill
a goroutine from outside. So if the caller stops caring about an operation (the user pressed Ctrl+C, a
timeout passed, the session ended), the operation itself must notice and stop. It needs to be told. A
`context.Context` is the thing that tells it.

It is an interface with four methods:

- `Done()` returns a channel that is closed when the work should stop,
- `Err()` says why (`context.Canceled` or `context.DeadlineExceeded`),
- `Deadline()` says when it will be stopped, if known,
- `Value(key)` carries data that belongs to this one request.

Contexts form a **tree**. You never change one; you derive a child that is stricter:
`WithCancel`, `WithTimeout`, `WithDeadline`, and their `...Cause` variants that record a reason. Lab `tree`:
cancelling `session` also ends `request` below it, at once; `root` above and `other` beside it are untouched.
Cancellation flows down, never up.

Every `With...` returns a `cancel` function. Call it when you're done, even if the timeout would fire anyway:
it frees the timer. Hence `defer cancel()`; `go vet` reports a forgotten one.

Lab `sleep` is the whole mechanism in six lines: wait for the timer **or** for `ctx.Done()`, whichever comes
first. That `select` is module 12; for now read it as "whichever happens first". Any blocking function you
write yourself is cancellable the same way.

So where does it apply? **Everywhere something waits.** By convention, every function that blocks or does I/O
takes `ctx context.Context` as its first parameter: HTTP requests, database queries (`QueryContext`),
subprocesses (`exec.CommandContext`), network dials, and your own loops and waits. `slog` has `InfoContext`
so handlers can pick request data out of it.

For the bot this means one idea replaces three from the Python code. There, a `stop` event is passed down, tasks
get cancelled, and `asyncio.timeout()` blocks wrap the waits. Here it is one tree: a root context that ends
on SIGTERM, a session context under it that ends when the stream does, and a request context with a timeout
under that.

| | "Stop that" | Request-scoped data |
| --- | --- | --- |
| Go | `ctx` passed explicitly; the callee checks | `ctx.Value` |
| Java | `Thread.interrupt()`, `Future.cancel()` | `ThreadLocal`: MDC, `SecurityContextHolder`, request scope |
| Python asyncio | `task.cancel()` raises `CancelledError` at the next `await` | `contextvars` |
| PHP | none needed: the process ends with the request | globals, the container |

Go has no thread-locals because goroutines have no identity. What Spring keeps invisibly per thread, Go passes
visibly per call. Nothing is injected into your code: a function that never looks at its context can't be
cancelled.

The rules, and their reasons:

- First parameter, named `ctx`. Don't keep one in a struct: a context belongs to one operation, a struct lives
  longer. Your Webkicks client holds the HTTP client and the session id; each method takes a `ctx`.
- `context.Background()` only at the very top (`main`, and tests use `t.Context()`).
- `Value` is for data that travels with a request across API boundaries, like a request id. It is not a bag
  for optional parameters. The bot will probably never use it; the web interface will.

### How HTTP uses it

Lab `timeout`. The client gives up after 200 ms. `Do` returns an error that wraps
`context.DeadlineExceeded`, so `errors.Is` finds it under the `*url.Error`. The server notices as well: its
`r.Context()` is cancelled when the client goes away. You'll write that side for the web interface.

The context covers the **whole exchange, including reading the body**. That is why `defer cancel()` in your
`loadConfig` is right: the body is read inside `fetchConfig`, before the cancel runs. Cancel earlier and the
read fails.

### The HTTP client

`http.Client` is policy: redirects, cookies, an overall timeout. Under it sits an `http.Transport`: the
connection pool, TLS, proxies, HTTP/2, compression. The seam between them is the interface
`http.RoundTripper`, one method, which is where tests and wrappers plug in.

What that means in practice:

- **A non-2xx status is not an error.** Lab `status`: the 404 comes back with `err == nil`. Only failing to
  get an answer is an error. You already check `resp.StatusCode`.
- **Always close the body, bound its size, and drain short error bodies.** `io.ReadAll(resp.Body)` trusts the
  server with all 64 MB of your pod's memory; wrap finite responses in `io.LimitReader(resp.Body, maxBytes)`.
  And if you return early on a 4xx/5xx status without reading the remaining bytes (`io.Copy(io.Discard,
  io.LimitReader(resp.Body, 4096))`), Go cannot reuse the TCP connection for the next request.
- **`http.DefaultClient` has no timeout** and is a global that any package can modify. With a context on every
  request the first is harmless. Still, create your own `*http.Client` in `main` and pass it in: no shared
  global, and a test can pass a different one. That is dependency injection, done with a parameter. If you
  customise the transport, **never start from `&http.Transport{}`** (its zero fields disable proxy env vars,
  dial timeouts, HTTP/2 defaults and sensible idle pool sizes); start from
  `http.DefaultTransport.(*http.Transport).Clone()`.
- **`Client.Timeout` counts until the body is fully read.** Useless for a chat stream that never ends. The
  stream needs a different kind of timeout ("nothing arrived for three minutes"), which needs module 14.
- **Compression is transparent**: the transport asks for gzip and decompresses, unless you set
  `Accept-Encoding` yourself.
- **Redirects are followed** (up to ten). **Cookies are not kept** unless you give the client a `Jar`.
- Bodies are bytes. Nothing decodes a charset for you.

The last three matter for porting. The Python bot uses aiohttp, which keeps cookies by default, follows
redirects, and decodes text using the response's charset. The Go client behaves differently in two of those
three. Whether Webkicks needs cookies is a question for the recorded traces, not for a guess.

A form POST is a request with a body of `url.Values{...}.Encode()` and the content type
`application/x-www-form-urlencoded`.

### Time

- `time.Duration` is an `int64` of nanoseconds (module 01). `time.Time` is a moment, used as a value.
- `time.Now()` carries two readings: the wall clock and a **monotonic** clock (the `m=+0.0001` in lab `clock`).
  `time.Since` and `Sub` use the monotonic one, so they survive clock changes. Python makes you choose
  `time.monotonic()` yourself; Go does it for you.
- Because of that second reading and the location, `==` on times is nearly always wrong. Lab `clock`:
  the same moment in Berlin and in UTC is `Equal` but not `==`.
- `Add` moves along real, elapsed time. One minute after 01:59 on the last Sunday of March is 03:00.
- Formatting uses an example instead of codes: you write how the reference time `Mon Jan 2 15:04:05 MST 2006`
  should look. `"15:04"` is Python's `%H:%M`.
- `time.LoadLocation("Europe/Berlin")` needs a time zone database. Your machine has one. A minimal container
  doesn't, and then it fails at run time (module 15).
- Code that asks for the time is hard to test. The Python `Bot` takes a `clock` function for this reason. In
  Go: a field `now func() time.Time`, set to `time.Now` in production and to anything in tests.

## Build

The Webkicks client (`webkicks.py`; `docs/webkicks-protocol.md`): `login`, the stream URL, `send`,
`keepAlive`, `logout`, and opening the stream. Your tutor states the rules for each. Opening the stream returns
the body for module 06's line reader; its idle timeout waits for module 14.

Decisions for you:

- What does the client struct hold, and what does each method take? Who creates the `*http.Client`?
- Every request needs the User-Agent. A helper that builds requests, or a `RoundTripper` that wraps the
  transport and adds the header? Write the second at least as an experiment: it is five lines and shows what a
  one-method interface buys.
- Redirects and cookies: look into `../wkqb-bot/traces/` for `Set-Cookie` and 3xx answers in the login.
- The Python client retries a request once when a pooled connection had been closed by the server. Read
  `shouldRetryRequest` in `net/http/transport.go` and decide whether Go's transport already covers that case.
- `send` must tell three outcomes apart: sent, not logged in, refused. Use the error kinds from module 05.
- The `get_sid` answer claims ISO-8859-1 and is ASCII; the stream is UTF-8 without saying so. What do you have
  to do about either?

All tests run against `httptest` servers.

2. **Audit your pre-course `config.go`.** Re-read `fetchConfig` and `loadConfig` with modules 05 to 07 in
   front of you (`http.DefaultClient`, unbounded `io.ReadAll`, non-200 body draining). Fix what needs fixing,
   with tests.
3. **A walking skeleton (`!ping` → `Pong!`).** You now have settings, credentials, the Webkicks HTTP client,
   the stream line reader, event parsing, and `parseCommand`. Write one end-to-end integration test (no extra
   goroutines yet) that logs into an `httptest` Webkicks stub, reads a stream containing a `!ping` message, and
   sends `Pong!` back. Seeing the full loop work once now makes Parts II and III concrete. Real chat accounts
   still wait for module 14.

## Read

- Go blog: [Go Concurrency Patterns: Context](https://go.dev/blog/context) and [Contexts and structs](https://go.dev/blog/context-and-structs).
- `go doc context`, the package comment. It contains every rule above, in the authors' words.
- Source: `net/http/client.go`, the doc comment of `Client`, and `transport.go`'s `shouldRetryRequest`.

## Check yourself

1. Explain a context to a PHP developer who has never needed one. Why does Go need it and PHP not?
2. Give three uses of a context that have nothing to do with HTTP.
3. Why must you call `cancel` even when the timeout will fire anyway?
4. Why is `Client.Timeout` wrong for the chat stream, and what kind of timeout does the stream need?
5. Two `time.Time` values print the same but `==` says false. Give two possible reasons.
