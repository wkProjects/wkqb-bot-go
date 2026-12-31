# 08 · Testing

**Go:** the `testing` package in depth, fixtures, fuzzing, benchmarks, fakes, a first HTTP server
**Your code:** the table tests, `t.Run`, `t.Setenv`, `httptest.NewServer`
**Bot milestone:** a fake Webkicks server, recorded chat lines as tests · **Lab:** tests in `lab/m08`

## Warm-up

1. What are the four methods of `context.Context` for? (Names don't matter; jobs do.)
2. You cancel a context. What happens to its children, its parent, its siblings?
3. Does `http.Client.Do` return an error for a 500 answer? What must you always do with the body?
4. What is in an interface value, and when is it nil?
5. How do you find out whether a wrapped error is "not logged in"? Whether it carries an HTTP status?

## Predict, then run

The experiments are tests this time, in `lab/m08/m08_test.go`.

```sh
go test ./m08 -run TestOrder -v                  # predict the order of the eight log lines
go test ./m08 -run TestReverse                   # passes. Is reverse correct?
go test ./m08 -fuzz FuzzReverse -fuzztime 10s    # which input will it find?
go test ./m08 -run '^$' -bench . -benchmem       # allocations per call: guess both numbers
```

After the fuzz run, look into `lab/m08/testdata/` and run plain `go test ./m08` again.

## Concepts

### What you already do, named

A test is a function `TestXxx(t *testing.T)` in a file ending in `_test.go`. Those files are compiled only for
`go test`. Yours are in package `main`, so they see unexported names (a test in package `main_test` would see
only the exported ones, like a user of the package). Table tests with `t.Run` give every row a name, a
separate result, and the ability to run alone: `go test -run 'TestParseCommand/!_!greet'`.

Go has no assertion functions, on purpose: you write the `if` and the message. The convention
`f(input) = got, want want` puts everything needed into the failure line. `t.Error` records a failure and goes
on; `t.Fatal` stops this test, for when going on makes no sense.

### The tools on `t`

Lab `TestOrder`: a subtest runs to its end, cleanups included, inside the `t.Run` call. In the parent, `defer`
runs when the function returns, and only then the `t.Cleanup` functions, last registered first.

Why `Cleanup` exists beside `defer`: a helper can register it. A helper that starts a server calls
`t.Cleanup(server.Close)` itself and the test using it has nothing to remember.

- `t.Helper()` in a helper makes failures point at the caller's line.
- `t.TempDir()` gives a directory that is removed afterwards. `t.Setenv` restores the variable.
  `t.Context()` is a context that ends with the test.
- `t.Parallel()` lets tests of a package run at the same time. It can't be combined with `t.Setenv`, because
  the environment belongs to the whole process.
- Useful flags: `-run` and `-v`; `-count=1` to bypass the result cache; `-race` (module 13, but start using it
  now); `-shuffle=on`; `-cover`, and `-coverprofile=c.out` followed by `go tool cover -html=c.out` to see
  which lines no test reaches.

### Files as test data

A directory named `testdata` is ignored by the build and is the place for inputs. The Python bot has lines
recorded from real chats in `tests/fixtures/lines-*.jsonl`, each with the event it should parse to. They are
the most valuable tests the project has, because nobody made them up.

A **golden file** holds expected output; the test compares, and a flag such as `-update` rewrites the file
when the change is intended. Use it when output is large and reviewing a diff is easier than writing
expectations by hand.

### Fuzzing

Lab `FuzzReverse`. The table test passes and `reverse` is wrong. A fuzz test doesn't list examples. It states
**properties** that hold for every input: reversing twice gives the original; valid UTF-8 stays valid. The
fuzzer generates inputs, guided by which code paths they reach, and finds a multi-byte character within
seconds.

The failing input is written to `testdata/fuzz/FuzzReverse/`. From then on plain `go test` runs it, so the bug
can't come back unnoticed. Commit those files.

Fuzzing fits functions that take outside input and have properties you can name. The bot has several:
`parseLine` must never panic, whatever arrives; `fit` must return at most 820 bytes of valid UTF-8, and a
prefix of its input before the ellipsis; `render` must never produce a line that starts with `/` unless the
template did.

### Benchmarks

`BenchmarkXxx(b *testing.B)` with `for b.Loop() { ... }`. Lab: `+=` on a string in a loop allocates a new
string each round, 300 allocations for 300 words and time that grows with the square of the length;
`strings.Builder` needs about ten. Measure before you optimise, and look at allocations as well as time:
`-benchmem`.

### Fakes, and a first server

Go has no mocking framework in its standard library, and the culture prefers **fakes**: small, working
stand-ins written by hand. Small interfaces make them cheap. A dependency comes in as a parameter or a struct
field; the test passes a fake. That is all the dependency injection there is. Coming from Spring, this will
feel bare at first.

For HTTP there are two levels. `httptest.NewServer(handler)` runs a real server on a local port; your client
tests use it. `httptest.NewRecorder()` calls a handler without any network; that is for testing servers.

The handler is where you write your first server-side Go. `http.Handler` is an interface with one method,
`ServeHTTP(w, r)`. `http.HandlerFunc` turns a plain function into one. `http.NewServeMux()` routes:

```go
mux := http.NewServeMux()
mux.HandleFunc("POST /{chat}/api", fake.api)        // method and wildcard in the pattern
mux.HandleFunc("POST /cgi-bin/chat.cgi", fake.send)
```

Inside a handler: `r.PathValue("chat")`, `r.FormValue("job")`, `w.WriteHeader(...)`, `fmt.Fprint(w, ...)`. A
response that keeps going, like the chat stream, writes a piece and then flushes it:
`http.NewResponseController(w).Flush()`.

### Time in tests

Tests that wait are slow and tests that race the clock are flaky. Two answers: pass the clock in (module 07),
or run the test in a bubble with a fake clock, `testing/synctest` (module 14).

### When a test crashes or hangs

Two diagnostic habits pay off long before production:

- **Reading a Go stack dump.** When a test panics—or times out (`go test -timeout 10s`, or `Ctrl+\` / `SIGQUIT`
  in a terminal)—Go prints every goroutine: `goroutine 7 [chan receive]:` or `[select]:` or `[IO wait]:`,
  followed by call frames from innermost to outermost. Unlike a Java exception trace, you see *what every
  parked goroutine is waiting on*, which usually points straight at a stuck handler or unclosed stream.
- **Inspecting Go values in a debugger.** Step through one failing subtest in GoLand (or `dlv test`) at least
  once here: expand a slice to see `len` beside `cap`, and an interface variable to see its concrete dynamic
  type beside its data pointer.

## Spot the bug

Why does every test that calls `newTestServer` fail with "connection refused"?

```go
func newTestServer(t *testing.T, body string) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, body)
	}))
	defer srv.Close()
	return srv.URL
}
```

## Build

1. **Recorded lines as tests.** Bring the JSONL fixtures into `testdata/`. Each line has `line`, `event` and
   `fields`. Reading the file is easy (`bufio.Scanner`, `json.Unmarshal`). The design question is how a generic
   `fields` object is compared with your typed events. Sketch two ways before choosing.
2. **Fuzz** `parseLine`, `fit` and `parseCommand`. Name the properties first, in words. Let each run for a
   minute. Whatever it finds becomes a regression test.
3. **A fake Webkicks** (`tests/fake_webkicks.py`): a handler that knows accounts and sids, records what was
   sent, and serves a stream your test can write lines into. Then move the client tests from module 07 onto
   it. Design its API for the tests of modules 12 to 14, which will make it close streams, refuse logins and
   go silent.
4. **Look at coverage once**, as HTML. Not to reach a number: to see which branches no test has ever taken.

## Checkpoint A: without help

Part I ends here. Do this alone: no tutor, no assistant, no course text; `go doc` and the standard library
source are allowed. About two hours.

Write a small command line tool `wklines` in a directory of its own. It reads recorded chat lines in the JSONL
fixture format from standard input and prints how many lines there were per event name, most frequent first,
ties in alphabetical order. Lines that aren't valid JSON are counted and reported on standard error. The exit
status is 1 if there were any. Table tests included.

Then, in the journal, from memory, ten sentences each:

- What makes a struct different from a class?
- What is a context, and what is it for outside HTTP?

Afterwards ask for a strict review of the tool, and compare your two texts with modules 02 and 07. What you
got wrong or left out goes on the missed list.

## Read

- `go doc testing`, the package comment, including the sections on fuzzing and subtests.
- Go FAQ: [Why does Go not have assertions?](https://go.dev/doc/faq#assertions) and [Where is my favorite helper function for testing?](https://go.dev/doc/faq#testing_framework)
- Tutorial: [Getting started with fuzzing](https://go.dev/doc/tutorial/fuzz). The lab is its first half.
- Source: `net/http/httptest/server.go`. A test helper from the standard library, with `Close` done properly.

## Check yourself

1. `defer` versus `t.Cleanup`: when does each run, and when do you need the second?
2. What can a fuzz test find that a table test can't? What can't it do?
3. Why are recorded lines better test data than lines you write yourself?
4. How does a test replace the bot's clock, HTTP client or random numbers, without any framework?
5. What is the difference between `httptest.NewServer` and `httptest.NewRecorder`, and which one tests what?
