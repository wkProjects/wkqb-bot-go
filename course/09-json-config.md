# 09 · JSON and the settings

**Go:** how `encoding/json` decides, optional values, custom decoding, enums, wire types and domain types
**Your code:** `config`, `parseConfig`, the default that survives `Unmarshal`
**Bot milestone:** the full settings, the stats and points clients · **Lab:** `go run ./m09` (`tolerant`, `optional`, `custom`, `dynamic`, `v2`, `enum`)

## Warm-up

1. What does a fuzz test state instead of examples? Give one property of `fit`.
2. Why is a lower-case struct field invisible to `encoding/json`?
3. `var s []string` and `s := []string{}`: where do they behave differently?
4. Which kind of error design fits "the caller needs the HTTP status": a sentinel or a type? How does the
   caller get at it?
5. What does `:=` inside a `case` clause do to a variable of the same name outside the `switch`?

## Predict, then run

Six experiments in `lab/m09/main.go`. `tolerant` is the important one: seven inputs into the same struct that
starts with `CommandSign: "!"`. For each, predict the struct afterwards **and** whether there is an error.
Then run `v2` with the same inputs and note every difference.

## Concepts

### How decoding decides

`encoding/json` walks your struct by reflection, matches JSON keys to exported fields through their tags, and
converts. Lab `tolerant` shows its rules (for the classic package):

- Unknown keys are ignored.
- Keys match **case-insensitively**: `BOT_ID` fills `bot_id`.
- A key that is missing leaves the field as it was. This is how your `parseConfig` gets its default: it sets
  `CommandSign` first and decodes on top.
- `null` leaves a string or number untouched and sets slices, maps and pointers to nil.
- A value of the wrong type is an error, **but decoding goes on**, and the rest of the struct is filled. You
  get an error and a half-filled struct. Never use the struct when `err != nil`.
- Broken syntax is found before anything is filled.

Compare that with the Python bot. Its `config.parse` runs every single value through helpers like `_str`,
`_int` and `_dict`: a wrong type becomes a default, a broken entry is left out with a warning, and the docstring
says why: "a bad setting can't crash the bot". Go's decoding is typed and all-or-error. This is the main design
decision of the module:

1. **Strict.** Any mismatch fails the load. On `!reload` the bot keeps its old settings; at start it retries.
   Simple. But one bad field stops a bot.
2. **Tolerant types.** Fields get types of their own that accept what Python accepts (see below).
3. **Untyped.** Decode into `map[string]any` and port the Python helpers one to one. Works, and throws away
   what the type system offers.

Who produces this JSON? wkqb-web's `ConfigExporter`, from the same project. Read it
(`../wkqb-web/src/Bot/ConfigExporter.php`) to see which types it guarantees and which fields pass user input
through. Then decide, per field if necessary.

### Two kinds of struct

The JSON's shape belongs to the web interface. What the bot wants to work with is different: compiled
patterns, parsed schedules, lower-cased lookup maps, enums, and a list of warnings. Keep two types: one that
mirrors the JSON exactly, and the `config` the bot uses, built from it by a function that validates and
reports warnings. You know this split from Spring as DTO and domain object. Here it is worth its cost,
because the checks have exactly one place to live.

### Optional values

Lab `optional`. A `bool` can't tell "false" from "not there". Three ways out:

- **Preset the default** and decode over it. What you do today. Right when a missing key means a default.
- **A pointer**: `*bool` is nil when the key is missing. Right when you must know the difference.
- **Look at the raw message**: decode into `map[string]json.RawMessage` and check for the key.

The settings have such a case: KI entries react to whispers unless `pattern.whisper` says otherwise, so
missing means true.

### Types that decode themselves

Lab `custom`. A type with the method `UnmarshalJSON([]byte) error` (pointer receiver) is asked to decode
itself, wherever it appears. The lab's `pause` reads `"2.5s"` into a duration. Notice its pair `MarshalJSON`
uses a **value** receiver—the deliberate exception from modules 02 and 06: decoding must mutate `*p`, while
encoding must work on plain `outbox` values as well as `*outbox` pointers. For values that are strings in
JSON, `encoding.TextUnmarshaler` is simpler and also works for map keys.

The settings need this at least once: a command's `reaction` is one line or a list of lines, because old
exports had both.

One trap: inside `UnmarshalJSON`, calling `json.Unmarshal` on the **same type** calls your method again, for
ever. Decode into a different type: a plain `string`, a `[]string`, or a local `type plain T`.

### Enums

Go has no `enum`. Lab `enum` shows the idiom and its holes:

```go
type light int

const (
	red light = iota
	amber
	green
)
```

`iota` counts from 0 within a `const` block. You get a distinct type, named constants and methods such as
`String()`. You don't get a closed set: `light(7)` and `l = 99` compile, and the zero value is `red` whether
that makes sense or not. So:

- Choose the zero value deliberately. Often the first constant is the safest default or an explicit "unknown".
- Validate where values enter. The Python bot does: an unknown `guest_mode` becomes `IGNORE`, an unknown
  `whisper_mode` becomes `PUBLIC`.
- A `switch` over an enum should have a `default`.

When the numbers are part of a protocol, as with `guest_mode` 0, 1, 2 here, write them out instead of relying
on the order of an `iota` block.

### Without a struct, and encoding

Lab `dynamic`. Decoding into `any` gives `map[string]any`, `[]any`, `string`, `bool`, `nil`, and **`float64`
for every number**. Large integers lose precision. Key order is lost.

Encoding has its own rules: a nil slice or nil map becomes `null`, while an empty slice becomes `[]` and an
empty map `{}`; `omitempty` drops empty values, `omitzero` drops zero values (the difference matters for
structs such as `time.Time`); unexported fields never appear. The stats report has both an optional field
(`received_seconds_ago`) and a `messages` map that `wkqb-web` requires to be `{}` rather than `null` when
empty.

For a stream of JSON values, such as a JSONL file, `json.NewDecoder(reader)` decodes one value per `Decode`
call until `io.EOF`.

### v1 and v2

Your toolchain has both `encoding/json` and `encoding/json/v2`. Lab `v2` shows differences I verified on Go
1.27.5: v2 matches keys case-sensitively, encodes a nil slice as `[]`, fills fields as it goes even when a
later syntax error follows, and reports where in the document an error is. `go doc encoding/json/v2` lists
all of them. Decide which one the bot uses from that documentation, not from articles, which are mostly older
than the package.

### Reflection, briefly

`encoding/json` works by asking types about themselves at run time (package `reflect`). It is how one function
can fill any struct. The price: mistakes show up when the program runs, not when it compiles, and it is
slower. Spring does nearly everything this way. Go code does it rarely and prefers code you can read. You
will use reflection-based libraries often and write reflection almost never.

## Build

1. **The full settings** (`config.py`). The postponed fields are all due now. Port them in slices, each with
   tests: users, quotes, greetings, calendar, custom commands, KI patterns, the two word games, quizzes, the
   API addresses, points. `parseConfig` gains a list of warnings; the postponed warning about an invalid
   command sign comes with it. Cron expressions and regexes are only kept as text for now; module 10 compiles
   them. Once three or four representative sections (defaults, enums, custom decoding, warnings) are in your
   fingers and the rest are plain struct repetition, let your tutor draft the remaining boilerplate test-first
   and review it strictly yourself.
2. **Three small HTTP clients** in JSON: the stats report (`stats.py`: 4xx means refused, don't retry;
   anything else may work later), the points API (`points.py`: status 409 means switched off), and changing
   the ignore list (`config.py`, `change_ignored`). After the second you'll see repetition. Extract what is
   common only when you have seen it three times.
3. `Counts` from module 03 gets its `report`.

## Read

- `go doc encoding/json.Unmarshal`: the rules above, in full.
- Go blog: [The Laws of Reflection](https://go.dev/blog/laws-of-reflection). Dense; it explains interface
  values again from another side.
- Source: `time.Time`'s `UnmarshalJSON` in `time/time.go`. A custom decoder from the standard library.

## Check yourself

1. `json.Unmarshal` returned an error. May you use the struct? What is in it?
2. Three ways to tell a missing `false` from an explicit one. When do you use which?
3. What does `iota` give you, and name two things a Java `enum` guarantees that it doesn't.
4. Why keep one struct for the JSON and another for the bot?
5. Why does a custom `UnmarshalJSON` loop for ever if it decodes into its own type, and how do you avoid it?
