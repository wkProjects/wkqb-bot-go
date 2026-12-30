# 11 · The bot and its games

**Go:** method values, closures, function types, generics, iterators, composition, wiring by hand
**Bot milestone:** commands, greetings, KI, quotes, calendar, games, points: everything the bot does, still without I/O
**Python source:** `bot.py`, `games.py` and their tests · **Lab:** `go run ./m11` (`dispatch`, `closure`, `generics`, `iterate`)

This is the largest module. It has few new concepts and a lot of code, and that is its purpose: here the
first ten modules get used, mixed, until they are habits.

## Warm-up

1. Why can't an embedded struct's method call the outer type's "override"? What do you do about it?
2. Where should an interface be declared: with the type that satisfies it, or with the code that uses it? Why?
3. What does Go's minimal version selection pick, and what follows for reproducible builds?
4. Who owns a map that a method returns? Give the two honest answers for `Counts.take`.
5. What is the difference between a method value `c.inc` and a method expression `(*counter).inc`?

## Predict, then run

Four experiments in `lab/m11/main.go`. In `dispatch`, predict the turtle's final position and the two printed
types. `generics` has three commented lines: compile or not?

## Concepts

### The shape to keep

The first lines of `bot.py`: "The Bot does no I/O itself: answers go into the outbox, settings come through
the reload callback." The games go further: every call returns the lines to send, and time and randomness
are passed in. That is why 2,200 lines of Python tests run without a network, a clock or a sleep.

Keep that shape. Events in, lines out, time as a parameter. Everything in this module is testable with table
tests.

### A table of methods

Lab `dispatch`. `(*turtle).forward` is a method expression: a plain function whose first parameter is the
receiver. A map from names to such functions is a command table. The Python bot's `_SYSTEM_COMMANDS` is the
same thing, a dict of `Bot._ping`, `Bot._quit` and so on, with a kind for the statistics next to each.

The alternative is a `switch` on the command name. Both are fine. The table can be listed, tested for
completeness, and extended without touching the dispatcher.

### Closures and function types

Lab `closure`. A function literal captures the **variables** around it, not their values at that moment:
`get` returns 2, because `x` changed after the closure was made. Each call of `counter()` creates a new `n`,
so the two counters don't share.

The loop case prints `0 10 20`: every iteration has its own `i`. That is the rule since Go 1.22, selected by
your `go.mod`. Older code and older answers on the web work around a single shared `i`.

A function type can stand in for a one-method interface. The Python games take
`Scores = Callable[[str], bool]` to ask whether a player gets points; in Go, `type scores func(user string)
bool` does the same, and a closure over the bot's state satisfies it. Use a function type when there is one
operation, an interface when there are several or when the thing has state of its own.

### Generics

Lab `generics`. A function or type can take type parameters, with a **constraint** saying what the type must
be able to do:

- `any`: nothing is required.
- `comparable`: usable with `==`, and so as a map key. `set[[]string]` doesn't compile.
- A union such as `int64 | float64`: exactly these types. With `~int64` every type *based on* `int64` counts,
  which is what lets `time.Duration` in. `sumExact(time.Second, ...)` fails, `sumApprox` works.
- `cmp.Ordered`: everything `<` works on.

The type arguments are usually inferred from the call. The last commented line fails because one `T` can't be
`int`, `float64` and `Duration` at once.

When to write them: containers and algorithms that are the same for every element type. `slices` and `maps`
are the model. When not: if an interface with methods says it, use the interface. One limit that surprises
Java people: a method can't have type parameters of its own, only its type can.

You will mostly **use** generics, and write two or three small ones. A `set[T]` is a likely one: the bot
tracks guests, seen users and players.

### Iterators

Lab `iterate`. `for i := range 3` counts. `for x := range f` works for functions of a certain shape: `f`
gets a `yield` function and calls it once per element; when the loop body breaks, `yield` returns false and
`f` must stop. That is what the "(stopped early)" in the output shows.

In practice you consume them. `maps.Keys(m)` returns an iterator, not a slice, which is why sorted keys are
`slices.Sorted(maps.Keys(m))`. `strings.SplitSeq` splits without building the slice. `slices.Collect` turns
any iterator into a slice.

### Games without a base class

Module 06 showed why the Python `Game` class can't be translated with embedding alone. Now design it:

- What does the bot call on every game? That is the interface. Look at how `bot.py` uses `self.games`.
- What do all games share? `running`, `deadline`, the `awards` list, `award` and `awarded`. That is a struct
  to embed.
- What is shared logic that needs the concrete game? `tick` calls `timeout`. That is a function taking the
  interface.

Each game is a small state machine: a few states, moves that are legal in some of them, a deadline. Write the
states down before the code. Time is a `now` parameter, randomness a `*rand.Rand` you pass in:
`rand.New(rand.NewPCG(1, 2))` gives the same sequence every time, which is what tests need.

### Wiring by hand

The Python `Bot.__init__` takes its collaborators as arguments: the outbox, a reload function, the points API,
a random source, a clock. Do the same. There is no container and no annotation. `main` (later the runner)
creates everything and passes it down, and that single place shows the whole structure of the program.

For the many optional knobs that tests want to turn (the Python `Runner` has eight), a struct of options with
defaults is the simplest tool.

One thing changes character. In Python, the commands that talk to wkqb-web (`!reload`, `!ignore`, the points
commands) are `async` and awaited. In Go they are ordinary calls that block, so they need a `ctx`, and
somebody must decide what the bot does meanwhile. Give those calls an interface and a `ctx` parameter now.
What happens around them is module 12's question.

### Security is behaviour

The docstrings of `bot.py`, `games.py` and `tokens.py` state rules that exist because the bot may be a chat
admin: everything that comes from the chat is HTML-escaped before it is repeated; no line the bot sends may
begin with text from the chat, or `!quiz /kick NAME` would make the bot kick someone. These are easy to lose
in a port, because the code works without them. Each needs a test that fails when the rule is broken.

## Build

The Python tests (`tests/test_bot.py`, `tests/test_games.py`) are the specification. Port tests with each
piece. A workable order:

1. Commands: reconcile your `parseCommand` with what the Python bot accepts (it uses one regex; name
   case-folded, parameter trimmed, the whole rest of the line). Then the table, with `!ping` and `!level`.
2. The other system commands: `!master`, `!admins`, `!mods`, `!ignored`, `!say`, `!bid`, `!quit`, `!reload`,
   `!ignore`, `!unignore`. Public answers and whispered ones.
3. Custom commands: minimum level, whisper mode, placeholders.
4. Quotes: `!quote`, `!zitat`, `!suche`, and by schedule.
5. Greetings: hello and welcome back, the six hours, the five seconds of delay, guests, custom greetings.
6. KI: the first matching entry reacts.
7. `tick`: due greetings, calendar entries, game timeouts.
8. Counting what was read and sent, by kind.
9. Games, one at a time: Hangman, Wordmix, Quiz, Zeitbombe, Heiße Kartoffel. Then cooldowns.
10. Points: the interface, a fake for tests, the commands.

The German texts are data. Copy them from the Python source.

After two games you'll know whether the third teaches you anything. If it doesn't, let your tutor port it
test-first and review it strictly yourself. Reading code critically is a skill this course should train too.

## Checkpoint B: without help

Alone again: no tutor, no assistant; `go doc`, the standard library source and your own code are allowed.

Invent a game the Python bot doesn't have and build it into your structure. For example Zahlenraten: the bot
thinks of a number, players guess, it answers higher or lower, there is a time limit and a winner. It must fit
your game interface, take time and randomness from outside, follow the security rules, and come with tests.

There is no reference to port from, so this shows what you can design yourself. Ask for a strict review
afterwards, and write down what the review found that you could have found.

## Read

- Go blog: [An Introduction To Generics](https://go.dev/blog/intro-generics) and [When To Use Generics](https://go.dev/blog/when-generics).
- Go blog: [Range Over Function Types](https://go.dev/blog/range-functions).
- Source: `go doc -src slices.Sorted`, `go doc -src maps.Keys`. A generic function and an iterator, each a
  few lines.

## Check yourself

1. Why does the bot's core do no I/O, and what does that buy in Go specifically?
2. A closure in a loop captured `i`. What does it see in Go 1.27, and what did it see before 1.22?
3. When is a function type better than an interface, and when the other way round?
4. What does `~int64` in a constraint allow that `int64` doesn't?
5. Explain how your games share code without inheritance. Which three tools did you use for which part?
