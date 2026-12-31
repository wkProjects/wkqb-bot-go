# 11a · The bot's core

**Go:** method values and method expressions, closures, function types, wiring by hand
**Bot milestone:** commands, greetings, KI, quotes, calendar, message counts—still without I/O
**Python source:** `bot.py` and `tests/test_bot.py` · **Lab:** `go run ./m11` (`dispatch`, `closure`)

Modules 11a and 11b build the bot's entire pure core. There are few new language mechanisms and a lot of
behaviour: here the first ten modules get mixed together until they become automatic.

## Warm-up

1. Give two reasons to split a package off, and one reason not to lock shared wire types inside bot-only `internal/` forever.
2. What does Go's minimal version selection pick, and what follows for reproducible builds?
3. Who owns a map that a method returns? Give the two honest answers for `Counts.take`, and say what happens if `take` returns a nil map to `json.Marshal`.
4. Why must `LogValue()` on a `credentials` value struct use a value receiver rather than a pointer receiver?
5. What is the difference between a method value `c.inc` and a method expression `(*counter).inc`?

## Predict, then run

Run `dispatch` and `closure` in `lab/m11/main.go` (`generics` and `iterate` belong to module 11b). In
`dispatch`, predict the turtle's final position and the two printed types.

## Concepts

### The shape to keep

The first lines of `bot.py`: "The Bot does no I/O itself: answers go into the outbox, settings come through
the reload callback." Keep that boundary. Events in, queued lines out, time and randomness passed in. Because
nothing touches a socket or sleeps, a thousand lines of tests run in milliseconds.

Before porting a section of `bot.py`, close the Python file for three minutes and sketch the Go structs and
methods yourself—especially asking whether zero values can be valid defaults. Then compare against Python's
edge cases.

### A table of methods

Lab `dispatch`. `(*turtle).forward` is a **method expression**: a plain function whose first parameter is the
receiver. A map from command names to such functions is a dispatch table. The Python bot's `_SYSTEM_COMMANDS`
is the same shape: a dict of `Bot._ping`, `Bot._quit` and so on, paired with the stats kind for each.

The alternative is a `switch` on the command name. Either works; the table lets you list commands, test that
every entry has metadata, and add one without editing a giant `switch`.

### Closures and function types

Lab `closure`. A function literal captures the **variables** around it, not a snapshot of their values at the
moment the closure was created: `get` returns 2 because `x` changed afterwards. Each call to `counter()`
allocates a fresh `n`, so two counters don't interfere.

The loop prints `0 10 20`: every iteration gets its own `i`. That rule arrived in Go 1.22 (selected by the `go`
line in `go.mod`). Older code and older blog posts copy `i := i` inside the loop to dodge a shared variable.

A **function type** can stand in for a one-method interface. Where Python passes
`Scores = Callable[[str], bool]`, Go writes `type scores func(user string) bool`, and any closure over the
bot's state satisfies it. Even better, a function type can have methods of its own—`http.HandlerFunc` in the
standard library is a plain function type with a `ServeHTTP` method so any function can satisfy `http.Handler`.
Choose a function type for one stateless operation; choose an interface when there are several methods or
obvious stateful implementations.

### Wiring by hand

Python's `Bot.__init__` receives its collaborators as parameters: outbox, reload callback, ignore-list
updater, points client, random source, clock. Do the same in Go. There is no DI container and no `@Autowired`:
`main` (and later the runner) constructs the pieces and passes them in, so one file shows the entire object
graph.

One seam changes character between Python and Go. In Python, commands that call `wkqb-web` (`!reload`,
`!ignore`, `!unignore`, points commands) are `async` and `await`ed inside `bot.handle`. In Go, HTTP calls
block, so they take a `context.Context`—and blocking inside the bot's event loop would freeze everything else
(module 12). Define small interfaces (or function types) with a `ctx` parameter for those external actions now;
module 12 decides how the event loop runs them without stalling ticks and chat events.

### Security is behaviour

Because a bot account is often a chat admin, Webkicks lets it send raw HTML and execute `/kick` or `/ban`. The
docstrings of `bot.py` and `tokens.py` enforce two invariants:

1. Everything coming from chat users is HTML-escaped before it is echoed back.
2. No outgoing message line may start with `/` because of user-supplied text (otherwise `!say /kick Anna` turns
   the bot into a weapon).

Porting logic without porting security tests is how regressions slip in. Every command that echoes chat input
needs an explicit HTML/leading-slash test.

## Spot the bug

Two bugs—one subtle closure bug, one chat-admin security hole:

```go
func buildAliases(bot *Bot, aliases map[string]string) map[string]func(user, arg string) {
	handlers := make(map[string]func(user, arg string))
	var target string
	for alias, cmd := range aliases {
		target = cmd
		handlers[alias] = func(user, arg string) {
			bot.outbox.Send(arg) // echo custom alias argument
			bot.runBuiltin(target, user, arg)
		}
	}
	return handlers
}
```

## Build

`tests/test_bot.py` is your behavioural specification. Port tests alongside each slice:

1. **Command parsing & dispatch:** reconcile `parseCommand` with Python's rules (command name case-folded, rest
   of line trimmed as parameter), then set up the command table with `!ping` and `!level`.
2. **System commands:** `!master`, `!admins`, `!mods`, `!ignored`, `!say`, `!bid`, `!quit`, `!reload`,
   `!ignore`, `!unignore`, including public vs whispered replies. (Once the first few system commands establish
   the pattern, let your tutor draft any purely repetitive info commands test-first for your review.)
3. **Custom commands:** minimum level, whisper mode, placeholders.
4. **Quotes:** `!quote`, `!zitat`, `!suche`, and scheduled quotes.
5. **Greetings:** hello and welcome back, the six-hour window, the five-second delay, guests, custom greetings.
6. **KI:** first matching entry wins, whisper rules, `$1`–`$9` groups.
7. **`tick`:** due greetings and due calendar entries (game timeouts join in module 11b).
8. **Statistics:** counting read and sent messages by kind.

The German chat texts are data—copy them verbatim from the Python source.

## Read

- Spec: [Method values](https://go.dev/ref/spec#Method_values) and [Method expressions](https://go.dev/ref/spec#Method_expressions).
- Go blog: [Fixing For Loops in Go 1.22](https://go.dev/blog/loopvar-preview).
- Source: `go doc -src net/http.HandlerFunc`. Five lines showing how a function type satisfies an interface—a
  pattern you'll use constantly in `wkqb-web`.

## Check yourself

1. Why does the bot's core do no I/O, and what does that buy in Go tests and concurrency?
2. A closure inside a `for` loop captures the loop variable. What does it see in Go 1.27, what did it see
   before Go 1.22, and how can you still accidentally share one variable across closures today?
3. When do you reach for a function type (`type reloadFunc func(context.Context) (config, error)`) versus an
   interface?
4. How does manual wiring in `main` replace Spring's container, and how do you keep constructors with many
   test knobs readable?
5. Name the two security invariants required because a bot may be a Webkicks chat admin.
