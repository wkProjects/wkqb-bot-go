# 11b · Games and points

**Go:** generics, type constraints, iterators (`iter.Seq`), composition without inheritance, state machines
**Bot milestone:** Hangman, Wordmix, Quiz, Zeitbombe, Heiße Kartoffel, cooldowns, points
**Python source:** `games.py`, `points.py`, `tests/test_games.py` · **Lab:** `go run ./m11` (`generics`, `iterate`)

## Warm-up

1. Why can't an embedded struct's method call an outer struct's "overridden" method? What replaces the template-method pattern in Go?
2. In a closure, what is captured: the value at the moment the closure is created, or the variable itself?
3. Where should an interface live: beside the implementation or beside the consumer? Why?
4. Two `time.Time` values represent the same instant in UTC and Berlin. What do `==` and `Equal` return?
5. When several independent cleanup steps can each return an error, how do you return them together without losing `errors.Is`?

## Predict, then run

Run `generics` and `iterate` in `lab/m11/main.go`. `generics` has three commented lines: predict whether each
compiles and why, then uncomment and verify.

## Concepts

### Generics

Lab `generics`. A function or type can take type parameters, bounded by a **constraint** (which is itself an
interface describing allowed types or methods):

- `any`: no operations assumed beyond copying and passing around.
- `comparable`: supports `==` and `!=`, and therefore works as a map key. `set[[]string]` fails to compile.
- Type unions such as `int64 | float64`: exact types only. Prefixing with `~` (`~int64`) includes every defined
  type whose underlying type is `int64`—which is why `sumApprox` accepts `time.Duration` and `sumExact` rejects it.
- `cmp.Ordered`: numbers and strings where `<` is defined.

Type arguments are usually inferred at the call site. The third commented line fails because a single type
parameter `T` cannot simultaneously unify `int`, `float64` and `time.Duration`.

When to write generics: general data structures and collection helpers whose logic is identical across types
(`slices`, `maps`, a small `set[T comparable]`). When **not** to: if runtime polymorphism over behaviour fits
an ordinary interface (`Game`), write an interface—don't parameterise `Bot[G Game]`. And remember a rule that
surprises Java developers: **methods cannot introduce their own type parameters**; only functions and types can.

### Iterators

Lab `iterate`. `for i := range 3` counts `0, 1, 2`. Since Go 1.23, `for x := range seq` also ranges over any
function matching `iter.Seq[V]` (`func(yield func(V) bool)`) or `iter.Seq2[K, V]`:

- The iterator calls `yield(v)` for each item.
- When the caller's loop hits `break` or `return`, `yield` returns `false`. **The iterator must stop
  immediately**—calling `yield` again panics! That is what `(stopped early)` demonstrates.

In daily code you mostly *consume* standard library iterators: `maps.Keys(m)` and `maps.Values(m)` return
iterators without allocating a slice (`slices.Sorted(maps.Keys(m))`), `strings.SplitSeq` and `strings.Lines`
walk pieces lazily, and `slices.Collect` materialises any iterator into a slice.

### Games without a base class

Module 06 (`embed`) showed why Python's `Game` base class—where `Game.tick()` calls `self.timeout()` on the
subclass—cannot work via struct embedding alone. Now put the Go replacement together:

1. **An interface (`game`)** declaring what the bot calls on every game (starting, handling a chat message,
   checking deadlines, reporting status/awards). Look at how `bot.py` interacts with `self.games`.
2. **An embedded state struct** holding data and leaf helpers every game shares (`running`, `deadline`,
   collected `awards`, `award(...)`), with no knowledge of the outer game.
3. **A plain function** (or bot helper) for shared orchestration like `tickGame(g game, now time.Time)` that
   checks the deadline and calls `g.timeout()` through the interface.

Each game is a small deterministic state machine. Write its states and valid transitions in the journal before
writing Go. Pass time in as `now time.Time` and randomness as `*rand.Rand` (`rand.New(rand.NewPCG(1, 2))` in
tests gives repeatable word picks, letter shuffles and bomb wires). Remember module 04's `ß` / umlaut folding
rules when checking player guesses in Hangman, Wordmix and Quiz!

## Spot the bug

Two bugs—one panics when a caller breaks out of the loop, one panics on the very first player:

```go
type set[T comparable] struct {
	items map[T]struct{}
}

func (s *set[T]) add(v T) { s.items[v] = struct{}{} }

func (s *set[T]) all() iter.Seq[T] {
	return func(yield func(T) bool) {
		for item := range s.items {
			yield(item)
		}
	}
}
```

## Build

Port tests from `tests/test_games.py` and `tests/test_bot.py` as you go:

1. **Game architecture + two games:** design the game interface and shared state, then build **Hangman** (text,
   image URLs, smilies, `ß` handling) and **Wordmix** (shuffling until different from the word, optional hints).
   Wire game `tick` timeouts into `Bot.tick`.
2. **Quiz, Zeitbombe, Heiße Kartoffel, and cooldowns:** after two or three games, ask honestly whether porting
   the fourth and fifth teaches you anything new. If it does (e.g. target passing in Heiße Kartoffel), write it;
   if the rest is transcription, have your tutor port it test-first and review every line and edge case yourself.
3. **Points:** the points client interface, an in-memory fake for tests, recording game awards, and the chat
   commands (`!punkte`, `!top`, `!resetpoints`, etc.), obeying the same security rules as module 11a.

## Checkpoint B: without help

Work alone again: no tutor, no assistant; `go doc`, the standard library source and your own repository code
are allowed.

Invent and integrate a game the Python bot doesn't have—for example **Zahlenraten** (the bot picks a secret
number in a range, players guess in chat, the bot replies higher/lower, with a deadline, attempt/cooldown rules
and point awards). It must plug cleanly into your game interface, take `now` and `*rand.Rand` from outside,
obey all HTML/leading-slash security rules, and include table tests.

Because there is no Python reference to translate, this tests whether your Go design holds up under new
requirements. Ask for a strict review afterwards, and note in the journal anything the reviewer caught that you
could have caught yourself.

## Read

- Go blog: [An Introduction To Generics](https://go.dev/blog/intro-generics) and [When To Use Generics](https://go.dev/blog/when-generics).
- Go blog: [Range Over Function Types](https://go.dev/blog/range-functions).
- Source: `go doc -src slices.Sorted` and `go doc -src maps.Keys`. One generic helper and one iterator, each a
  handful of lines.

## Check yourself

1. What does `~int64` in a type constraint permit that `int64` rejects, and why does `time.Duration` care?
2. Why didn't you make `Bot` generic over `Game`, and what restriction on Go methods surprises Java developers?
3. What contract must an `iter.Seq` function obey when `yield` returns `false`, and what happens if it ignores it?
4. Explain how your five games share state and timeout orchestration without class inheritance.
5. How do your game tests stay fast and 100% deterministic despite shuffles, random wires and timeouts?
