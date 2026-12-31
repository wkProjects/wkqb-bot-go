# 06 · Interfaces and embedding

**Go:** implicit interfaces, the `io` family, interface values and nil, type switches, embedding instead of inheritance
**Your code:** `error`, `io.ReadAll(resp.Body)`, `slog.NewTextHandler`, `HandlerOptions{Level: level}`, `"err", err`
**Bot milestone:** stream lines and chat events · **Lab:** `go run ./m06` (`typednil`, `embed`, `stringer`, `methodset`, `readers`, `typeswitch`)

## Warm-up

1. `errors.Is(err, errNotLoggedIn)` versus `err == errNotLoggedIn`: when do they differ?
2. When do the arguments of a deferred call get evaluated? When does the call run?
3. What is the receiver of a method, and what is a method expression like `(*counter).incPointer`?
4. `for _, p := range players { p.points++ }`: what is wrong?
5. Why does `\w+` in a pattern from the Python bot need a second look in Go?

## Predict, then run

Six experiments in `lab/m06/main.go`. `embed` is the one where Java, PHP and Python all agree with each other
and Go doesn't. In `stringer`, nobody calls `String` or `LogValue`: predict where the password still appears.

## Concepts

### An interface is a list of methods, and nobody signs up for it

```go
type Reader interface {
	Read(p []byte) (n int, err error)
}
```

Any type that has this method **is** an `io.Reader`. It doesn't declare it; there is no `implements`. The
file, the HTTP body, a string reader and a gzip decompressor are all readers, and none of them mentions the
others.

You know this idea from Python: it is `typing.Protocol`, and the Python bot's `Points(Protocol)` in
`points.py` is exactly a Go interface. In Java and PHP it works the other way: the implementing class names
the interface, so the interface must exist first and both sides depend on it.

That reversal changes where interfaces live:

- **The consumer defines the interface**, next to the code that needs it, with only the methods it calls. The
  bot needs something to queue lines on: that is an interface with one method, declared beside the bot. The
  outbox satisfies it without knowing it exists.
- **Keep them small.** One to three methods. The standard library's most used interfaces have one.
- **Accept interfaces, return concrete types.** A function takes an `io.Reader` and returns a `*bufio.Scanner`.
- **Don't write an interface until something needs it**: a second implementation, or a test that wants a fake.
  The Spring habit of `FooService` and `FooServiceImpl` for everything has no place here.

You have used interfaces all along: `error`; `resp.Body`, an `io.ReadCloser` that `io.ReadAll` accepts as an
`io.Reader`; `slog.Handler`, which is why a JSON handler is a one-line swap; `any`, the empty interface, in
`slog.Error("...", "err", err)`. Even `HandlerOptions{Level: level}`: that field's type is the interface
`slog.Leveler`, and your `slog.Level` value satisfies it. And `context.Context` is an interface too.

### What the standard library does with them

Lab `stringer`. `fmt` asks every value at run time: are you a `fmt.Stringer`? If so, `%v`, `%+v` and `%s` call
`String()`. Without it, `fmt` prints all fields, unexported ones included. `slog` asks the same about
`slog.LogValuer`. Without it, your password is in the pod's log.

Note what still leaks: `%#v` ignores `String()`. Redaction through an interface helps against accidents. The
safer habit is not to pass the secret around more than needed.

Lab `readers`. `bufio.Scanner` turns any reader into lines. The lab feeds it one byte at a time, so every
`ü` arrives in two reads, and it still works, because splitting happens on bytes and `\n` can never be part
of another character in UTF-8. The Python bot's `LineSplitter` needs an incremental decoder for this; the
problem doesn't exist here. The second half stacks readers: gzip on a buffer, a limit on gzip, a copy into
nothing. Each wraps the one below and none knows what it wraps. This is what small interfaces buy.

Know the scanner's limits: a line may be at most 64 KiB unless you give it a larger buffer with `Buffer`, and
a longer one ends the scan with `bufio.ErrTooLong`. The Python bot cuts lines at 256 KiB and carries on.

Another small interface worth knowing is `fs.FS` in `io/fs`: one method, `Open(name string) (fs.File, error)`.
A directory on disk (`os.DirFS`), files compiled into the binary (`//go:embed`), a zip archive and an in-memory
`fstest.MapFS` for tests all satisfy it. You'll meet it again in `wkqb-web` for templates, SQL migrations and
static assets.

### What an interface value is

Two words (module 02's `size` showed 16 bytes): the **type** of the value inside, and a **pointer** to it.
Calling a method looks up the function for that type. This is the only dynamic dispatch Go has.

An interface is nil only if **both** words are nil. Lab `typednil`: `validate` returns a nil `*parseError`
through the return type `error`. The interface now holds (type `*parseError`, pointer nil), and that is not
nil. `err != nil` is true and the caller reports an error that isn't one.

The rule: a function that returns `error` must say `return nil` literally. Never declare a variable of a
concrete error type and return it.

Lab `methodset`: `buffer{}` is not an `io.Writer`, `&buffer{}` is. `Write` has a pointer receiver, and the
value inside an interface has no address the call could use. So a type with pointer receivers satisfies
interfaces only through its pointer. The same experiment shows a **type assertion**: `w.(*buffer)` gets the
concrete value back (and panics if it's something else); `v, ok := w.(fmt.Stringer)` asks politely.

Connect `methodset` back to `stringer`: your `credentials` type is passed around **by value**. If you write
`func (c *credentials) LogValue() slog.Value` with a pointer receiver, then `slog.Info("login", "creds", creds)`
wraps a `credentials` value in `any`, whose method set does **not** include `*credentials` methods—so `slog`
silently skips `LogValue()` and prints the raw password! Formatting, redacting and marshalling interfaces
(`Stringer`, `LogValuer`, `json.Marshaler`) belong on value receivers whenever values of the type are used.

### A fixed set of types without inheritance

The Python bot has 24 event classes under `Event` and handles them with `match`. Lab `typeswitch` shows Go's
equivalent: an interface with an unexported method that only types in this package can have, one struct per
event, and a **type switch**. Inside each `case` the variable has the concrete type.

Two things to know. The compiler doesn't check that a type switch covers every type; write a `default` that
makes a forgotten case visible. And `==` on interface values works only if the type inside is comparable: an
event with a slice field panics when compared, so tests need `reflect.DeepEqual`.

The alternative is one struct with a `kind` field and every possible field. Fewer types, weaker checks. Decide
with the events in front of you.

### Embedding is not inheritance

Putting a type into a struct without a field name **embeds** it. Lab `typeswitch`: `message` embeds
`userEvent`, so `m.user` works as if the field were its own. That replaces the Python base class `UserEvent`
for sharing data.

Lab `embed` is the limit. `hangman` embeds `game` and defines its own `timeout`. `h.timeout()` calls
hangman's. But `h.tick()` is `game`'s method, its receiver is the `game` inside, and when it calls
`g.timeout()` it calls `game`'s. The embedded value doesn't know it is embedded. There is **no way back up**:
no `super`, no virtual methods.

This is exactly the shape of the Python `Game` class: `tick` in the base class calls `self.timeout`, which
each game overrides. That pattern (the template method) can't be translated with embedding. What works:

- an **interface** with the methods the bot calls on any game,
- an **embedded struct** for what all games share (the deadline, the collected awards, `award`),
- the shared logic that needs the concrete game as a **function** that takes the interface, not as a method of
  the embedded struct.

Embedding also works for interfaces: `io.ReadCloser` is `Reader` and `Closer` embedded.

## Spot the bug

Why does `check(true)` make the caller exit, and why does the log line leak the secret?

```go
type authError struct{ msg string }
func (e *authError) Error() string { return e.msg }

type token struct{ secret string }
func (t *token) LogValue() slog.Value { return slog.StringValue("<redacted>") }

func check(ok bool) error {
	var err *authError
	if !ok {
		err = &authError{"bad token"}
	}
	return err
}

func login(tok token) {
	slog.Info("checking", "token", tok)
	if err := check(true); err != nil {
		slog.Error("failed", "err", err)
	}
}
```

## Build

1. **Credentials that don't leak.** Decide what `fmt` and `slog` show for `credentials` and for anything that
   contains one. Tests that look at real log output.
2. **Lines from the stream** (`stream.py`). A function that takes an `io.Reader` and delivers lines. Decide
   with your tutor: a line longer than the limit, invalid UTF-8 (Python replaces it), `\r\n`, an unfinished
   last line. Test with `strings.NewReader` and `iotest.OneByteReader`. You'll notice that the Python class
   pushes chunks in while a Go reader is pulled from. Think about why each language ends up there.
3. **Events** (`events.py`, `docs/webkicks-protocol.md`). The event types and `parseLine`. Start with the
   lines that aren't table rows (keep-alive, chat started, taken over), then message, whisper, login, logout.
   Every regex goes through module 04's checks before you copy it. Hand-written table tests for now; the
   recorded lines become tests in module 08.

   There are 24 event types. When porting the next one stops teaching you anything, say so. The rest is
   transcription, and your tutor can do it for your review.

## Read

- Effective Go: [Interfaces](https://go.dev/doc/effective_go#interfaces) and [Embedding](https://go.dev/doc/effective_go#embedding).
- Go FAQ: [Why is my nil error value not equal to nil?](https://go.dev/doc/faq#nil_error)
- Source: `go doc -src io.ReadAll`, then `go doc -src io.LimitedReader.Read`. Two tiny pieces that compose
  with everything.

## Check yourself

1. Why do Go interfaces usually live with the code that uses them, when Java's live with the code that
   implements them?
2. A function returns `error` and the caller sees a non-nil error, although nothing went wrong. What happened?
3. Draw what `h.tick()` does in the `embed` experiment, and say how you'd get the hangman text.
4. Which interfaces did you use in `config.go` and `main.go` before this module? Name four.
5. Why can a `bufio.Scanner` split a UTF-8 stream at any byte boundary without breaking characters?
