# 04 · Strings, runes, regexp

**Go:** strings as bytes, runes, UTF-8, case folding, the `regexp` package
**Your code:** `utf8.RuneCountInString` in `validCommandSign`, `strings.Fields`, `strings.TrimSpace`
**Bot milestone:** placeholders in texts, shortening messages · **Lab:** `go run ./m04` (`runes`, `fold`, `escape`, `classes`, `syntax`, `linear`, `groups`)

## Warm-up

1. `b := a[:2]`, then `b = append(b, 99)`. Under which condition does `a` change?
2. What does a lookup of a missing key in a `map[string]int` return? How do you tell missing from zero?
3. You print a map twice and get two different orders. Bug or feature? How do you get a stable order?
4. Why is `chatURL` passed by value, while `json.Unmarshal` gets a pointer?
5. What is an untyped constant, and what does it buy you in `30 * time.Second`?

## Predict, then run

Seven experiments in `lab/m04/main.go`. For `runes`, count on your fingers before you run it. For `syntax`,
mark each pattern as accepted or rejected. `escape` has Python's output in its comment: compare character by
character.

## Concepts

### A string is a sequence of bytes

A Go string is an immutable sequence of **bytes**. By convention the bytes are UTF-8, and string literals in
source code always are, but nothing enforces it.

Lab `runes`:

- `len(s)` counts bytes. `"Grüße 👋"` has 12 bytes and 7 characters.
- `s[i]` is a byte. `s[2]` is 195, the first half of `ü`.
- `s[2:4]` slices bytes. Cut in the wrong place and you get invalid UTF-8, as `s[:3]` shows.
- `for i, r := range s` is the exception: it decodes UTF-8 and gives you each character as a **rune** with
  the byte offset where it starts. Offsets jump (0, 1, 3).
- A `rune` is an `int32` holding a Unicode code point. `[]rune(s)` converts to code points, `[]byte(s)` to
  bytes. Both copy.
- `string(rune(65))` is `"A"`. For the text `"65"` you need `strconv.Itoa`. `go vet` catches the mix-up.
- Strings never change. `b[0] = 'g'` changes the copy.

| | A string is | Its length counts | An emoji is |
| --- | --- | --- | --- |
| Go | bytes, UTF-8 by convention | bytes | 4 |
| PHP | bytes | bytes (`strlen`); `mb_strlen` for characters | 4 |
| Java | UTF-16 code units | code units | 2 |
| Python 3 | code points | code points | 1 |

Go's strings are PHP's strings, plus a `range` loop that understands UTF-8. Your PHP instincts (`strlen`
versus `mb_strlen`) carry over directly. Your Python instincts don't: `len("ü")` is not 1 here.

This is why `validCommandSign` uses `utf8.RuneCountInString`: "1 to 5 characters" is a statement about
characters. And it is why the Webkicks limit is the easy case in Go: Webkicks takes 820 **bytes**, the Python
bot has to encode to count them, and Go's `len` already does.

A substring shares memory with its origin, like a slice. Holding on to a short piece of a huge string keeps
the whole string alive; `strings.Clone` makes an independent copy.

Build long strings with `strings.Builder`, not with `+=` in a loop (module 08 measures the difference).

### Case

Lab `fold`. `strings.ToUpper("straße")` gives `STRAßE`; Python's `upper()` gives `STRASSE`.
`strings.EqualFold("straße", "STRASSE")` is false; Python's `casefold()` makes them equal. Go maps one
character to one character ("simple" case mapping), Python uses the full Unicode rules, where `ß` becomes `ss`.

The Python bot calls `casefold()` everywhere it compares names. Webkicks nicks are ASCII (`points.py`:
`[A-Za-z0-9_-]{1,50}`), so for names `strings.EqualFold` and `strings.ToLower` do the same job. For words
that users type, such as Hangman guesses or quiz answers, the difference is real. The Python games already
have a special case for `ß` (`games.py`, `_display`). Decide per use, and write the decision down.

`<` on strings compares bytes. Upper-case sorts before lower-case, and `ä` after `z`. Language-aware sorting is
not in the standard library (`golang.org/x/text/collate`).

### Escaping HTML

Lab `escape`. `html.EscapeString` and Python's `html.escape` escape the same five characters but spell two of
them differently: Go writes `&#34;` and `&#39;`, Python `&quot;` and `&#x27;`. A browser shows the same thing.
A test that compares the bot's output with strings copied from the Python tests does not. Expect this when
you port tests, and decide whether the Go bot's output may differ in spelling.

`html.UnescapeString` understands all forms, including the `&#47;` the bot uses to defuse a leading slash.

### Regular expressions

Go's `regexp` implements RE2, a different kind of engine from the backtracking ones in Python, Java, PHP and
JavaScript.

**It runs in linear time.** Lab `linear`: `(a|aa)+$` on a hundred thousand characters finishes at once. A
backtracking engine tries every way to split the run of `a`s, so its time explodes with the length; a few dozen
characters are enough to block it. The Python bot guards every user-written pattern with a 0.1 second
timeout and uses a third-party engine to be able to. Go needs neither.

**The price** (lab `syntax`): no lookahead or lookbehind, no backreferences. They can't be done in linear
time. The bot's own `_contains_word` in `bot.py` uses both lookarounds and will need another approach.

**ASCII by default** (lab `classes`): `\w`, `\d`, `\s` and `\b` only know ASCII. Python 3's know Unicode.
`^\w+$` doesn't match `grüße` in Go; `[\p{L}\p{N}_]` does. `\b` sees a word boundary between `ö` and `b`.
`(?i)` folds case one character to one. The Python bot recognises a command with `\w+`, so a command named
`grüße` is legal there. Whenever you port a pattern, check every class in it.

**Flags are written inside the pattern**: `(?i)` ignore case, `(?s)` let `.` match a newline (Python's
`DOTALL`), `(?m)` multi-line. Named groups are `(?P<name>...)`, as in Python. Lazy quantifiers like `.*?` work.

**Using it.** Compile once, at package level:

```go
var placeholder = regexp.MustCompile(`%([A-Za-z]+)%|\$(\d)`)
```

`MustCompile` panics on a bad pattern. For a pattern in your source code that is right: the program fails at
start, not later. For patterns that users enter, use `regexp.Compile` and handle the error. Write patterns
in raw strings (backticks), so a backslash is a backslash.

The method names follow one scheme, `Find(All)?(String)?(Submatch)?(Index)?`:

- `MatchString` is the yes or no,
- `FindString` the first match,
- `FindStringSubmatch` the match and its groups (lab `groups`: index 0 is the whole match),
- `FindAllStringSubmatch(s, -1)` all of them,
- the `Index` variants give byte positions,
- `ReplaceAllString` replaces with a template (`${1}` is a group), `ReplaceAllStringFunc` calls your function
  with each whole match. That function doesn't get the groups. You'll run into this in the build.

Python's `re.match` anchors at the start and `fullmatch` at both ends; Go has only searching, so you write `^`
and `$` yourself. Where alternatives overlap, the leftmost alternative wins, as in Python: `a|ab` finds `a`.

## Spot the bug

Three bugs hide in these ten lines—one panics on user input, one corrupts UTF-8, and one misses German words:

```go
func preview(userPattern, msg string) (matched bool, short string) {
	re := regexp.MustCompile(`(?i)\b` + userPattern + `\b`)
	matched = re.MatchString(msg)
	if len(msg) > 20 {
		return matched, msg[:20] + "…"
	}
	return matched, msg
}
```

## Build

From this module on, scaffolding fades: instead of your tutor spelling out the Python rules and Go signatures up
front, you read the Python source and propose the Go API first. Both pieces here are pure functions with table
tests.

1. **First solo step (without help): shortening messages** (`../wkqb-bot/src/wkqb/outbox.py`, `fit`, and its
   tests in `tests/test_outbox.py`). Do this step alone (~45–60 minutes; no tutor, `go doc` allowed). Read the
   Python implementation and tests yourself: a text longer than 820 UTF-8 bytes is cut and ends with `…`, never
   splitting a character, an HTML tag or an entity, and preferring a space nearby. List every rule in the
   journal, design the Go function signature, and implement it with table tests (look at `utf8.RuneStart`; how
   many bytes is `…`?). Ask for a strict review when done.
2. **Placeholders** (`../wkqb-bot/src/wkqb/tokens.py`, `render` and `no_command`). Read `tokens.py` and its
   docstring security rules first, close it, and propose your Go types, signatures and test cases to your tutor
   before coding. You'll cover `%USER%`, `%PARAM%` and friends, `%RANDOM%`, `R{a%OR%b}/R` for a random choice,
   and `$1` to `$9` for regex groups, expanded in a single pass with chat values HTML-escaped and leading `/`
   defused.
   Two things to solve: `ReplaceAllStringFunc` doesn't give you groups, and random choices must be deterministic
   in tests (look at `math/rand/v2` and what parameter `render` can accept).

The security rules in the docstring of `tokens.py` are behaviour. Each one needs a test.

## Read

- Go blog: [Strings, bytes, runes and characters in Go](https://go.dev/blog/strings).
- `go doc regexp/syntax`: the whole supported syntax on two screens.
- Source: `go doc -src strings.TrimSpace`. See how it handles ASCII fast and only then looks at runes.

## Check yourself

1. `len("Grüße")` is 7. Explain why to a Python developer, and tell them how to get 5.
2. What does `for i, r := range s` give you that `for i := 0; i < len(s); i++` doesn't?
3. Why can Go's `regexp` promise linear time, and what did it give up for that?
4. A pattern from the Python bot contains `\w+`. What do you check before you copy it?
5. Why is `MustCompile` right for a package-level variable and wrong for a KI pattern from the settings?
