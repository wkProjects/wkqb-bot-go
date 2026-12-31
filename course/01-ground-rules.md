# 01 · Ground rules

**Go:** packages, visibility, modules, declarations, zero values, constants, defined types, functions
**Your code:** all of it, especially `config.go` · **Lab:** `go run ./m01` (`shadow`, `constants`, `zero`, `jsonexport`)

## Warm-up

There is nothing older to recall yet, so these are about code you wrote. Answer in the journal before reading on.
Wrong answers are fine and useful; write them down anyway.

1. The type `config` is lower-case, its field `BotID` is upper-case. Why not `botID`?
2. `loadConfig` has two variables named `ctx`. Where does the second one start to exist, where does it end, and
   which one does `fetchConfig` receive?
3. `30*time.Second` compiles. Would `seconds := 30` followed by `seconds*time.Second`?
4. `parseCommand` returns three values. Can you keep them in one variable and unpack them later?
5. What lets `main.go` call `parseLogLevel`, which is in `logging.go`? There is no import for it.

## Predict, then run

Read each experiment in `lab/m01/main.go`, write down its output, run it. `constants` has two commented lines:
decide whether each would compile, then try.

## Concepts

### A package is a directory, not a file or a class

All `.go` files of a directory form one package and are compiled as one unit. A file is only a way to spread the
package over the disk. Declarations have no file scope (imports are the one thing that is per file), and their
order doesn't matter. That is why `main.go` sees `parseLogLevel` without importing anything.

| | Unit of code | Unit of visibility | Unit of distribution |
| --- | --- | --- | --- |
| Go | package (a directory) | the package: upper-case names are exported | module (`go.mod`) |
| Java | class | class, package and module modifiers | jar, module |
| PHP | file and class, in a namespace | class members; everything top-level is global | Composer package |
| Python | module (a file) | convention (`_name`) | distribution |

The consequence that surprises Java and PHP people most: **there is no `private` to a type.** Every function in
package `main` can read `credentials.password`. The wall is around the package. So "one flat `main` package
until there is a reason to split it" is a decision about encapsulation, and module 10 is about when a wall
earns its cost.

`package main` with a `func main()` is a program; every other package is a library. Imports are strings:
`"log/slog"` for the standard library, the module path plus directory for your own packages. An unused import
or unused local variable is a compile error, not a warning. Packages can't import each other in a circle.

Start-up order: package-level variables (in dependency order), then every `init()` function, then `main()`.
This matters from module 04 on, when a `regexp.MustCompile` at package level runs, and can panic, before `main`.

### Exported means capitalised, and nothing else

No keyword, no annotation. `BotID` is visible to other packages, `botID` isn't.

Lab `jsonexport`: `encoding/json` fills structs through reflection. It lives in another package, so it only
sees exported fields. An unexported field with a `json` tag is skipped **without an error**. Only `go vet`
tells you. That is the whole reason for `config`'s shape: the type is private to your package, but its fields
must be visible to the library that fills them.

### Naming

Go naming differs from Java, PHP and Python in a few small places that reviewers notice immediately:

- **MixedCaps everywhere.** `parseChatURL` and `CommandSign`, never underscores (`parse_chat_url` or
  `DEFAULT_SIGN`). Underscores appear only in file names (`config_test.go`) and struct tags (`json:"bot_id"`).
- **Initialisms keep one case.** `URL`, `ID`, `HTTP`, `JSON`, `API` stay all-upper or all-lower: `BotID`,
  `chatURL`, `parseChatURL`, `url`—never `BotId`, `parsedUrl` or `HttpClient`.
- **No `Get` on getters.** A method that reads `owner` is `Owner()`, not `GetOwner()`. Setter methods, when needed, keep `SetOwner`.
- **Length follows scope.** A loop index or a 5-line reader is `i` or `r`; a package-wide or exported name says
  what it is. Long names on tiny scopes add noise without clarity.

### The module

`go.mod` names the module (`github.com/wkprojects/wkqb-bot-go`, the prefix of every import path inside it; it
only needs to be a real address once somebody fetches it) and has the line `go 1.27.5`. That line is the
minimum Go version, and it selects language behaviour: some rules, such as loop variables being new in each
iteration (since 1.22), apply per module according to this line. An older `go` command that reads it will
fetch a newer toolchain or refuse. You have no dependencies, so there is no `require` and no `go.sum` yet;
module 10 changes that.

### Declarations: there is no uninitialised state

`var x T` gives `x` the **zero value** of `T`. `x := v` (only inside functions) infers the type from `v`. Lab
`zero` shows them all: `0`, `""`, `false`, and `nil` for pointers, slices, maps, channels, functions and
interfaces. A struct's zero value is all fields zero.

This is a different deal from the languages you know. A `string` can never be nil or null, and an `int` can't
be absent. If "absent" is a state you need, you must model it: a pointer, a second boolean result, or a value
you declare to mean absent. Your `loadConfig(ctx, path, url)` does the last: `""` counts as not set. Java
would reach for `null` or `Optional`, PHP for `?string`, Python for `None`.

### `:=` and shadowing

`:=` must declare at least one new variable on its left. Names on the left that already exist **in the same
scope** are simply assigned. In an inner scope, `:=` always creates new variables, even if the outer scope has
the same names. That is shadowing.

Lab `shadow`: `a, err := ...` at function level reuses the existing `err`. Inside the `if`, `b, err := ...`
creates a second `err` that dies at the closing brace, and the error of `Atoi("x")` is lost. The compiler
accepts it, since the inner `err` is used. `go vet` doesn't check this by default.

Your code has the harmless twin. Every `case` clause is a block of its own, so
`ctx, cancel := context.WithTimeout(ctx, 30*time.Second)` in `loadConfig` creates a second `ctx`. The right
side is evaluated first, with the outer one. From there to the end of the clause, `ctx` means the narrower
context, which is exactly what you want `fetchConfig` to get. Shadowing a context with a derived one is
idiomatic. Shadowing `err` is the classic bug.

### Constants are not variables

`const limit = 30` is an **untyped constant**: an exact number of unlimited precision that only gets a type
where it is used. That is why `1 << 100` is a legal constant although no integer type holds it, and why
`limit * time.Second` works: `limit` becomes a `time.Duration` right there.

A variable always has a type. `n := 30` is an `int`, and Go has **no implicit conversions between numeric
types**. Not `int` to `int64`, not `int` to `float64`. So `n * time.Second` is `int` times `Duration` and
doesn't compile; `time.Duration(n) * time.Second` does. The same rule gives `var f float64 = 1 / 2` the value
`0`: the division happens between two integer constants before the result becomes a float.

Java widens silently, PHP and Python juggle. Go never does, which removes a class of bugs and costs you some
conversions. Constants can only be numbers, strings, booleans and runes. There are no constant slices, maps or
structs.

### Defined types

`time.Duration` is declared as `type Duration int64`. That makes a **new type**: the same memory as an
`int64`, but a different identity, its own methods (`String()` is why `fmt.Println` shows `30s` and not
`30000000000`), and no mixing with plain integers without a conversion. `slog.Level` is `type Level int`; your
test names use its `String()`.

This is one of Go's main modelling tools, and it costs nothing at run time. A `type cid string` can't be
passed where a user name is expected. Java needs a wrapper class for that, PHP has nothing, Python's `NewType`
exists only for the type checker.

`type A = B`, with the equals sign, is something else: an alias, two names for one type. You will rarely write
one.

### Functions

**Several results**, not a tuple. `name, args, ok := parseCommand(...)` must take all three (or `_`). There is
no value that holds "the result of parseCommand", so the answer to warm-up 4 is no.

**Named results**, as in your `parseCommand`, are real variables that start at their zero value. They document
what comes back. A bare `return` returns them, which is best avoided outside tiny functions. Their real use is
together with `defer` (module 05).

**No overloading, no default parameters, no named arguments.** One name is one function. Options are passed as
a struct: your `main` does it with `&slog.HandlerOptions{Level: level}`, where every field you leave out keeps
its zero value, and `nil` means all defaults.

**Functions are values.** `strings.ContainsFunc(sign, unicode.IsSpace)` passes the function `unicode.IsSpace`.
Its type is `func(rune) bool`, and any function with that signature fits. Function types are compared by
shape, not by name.

**The comma-ok idiom.** Where other languages return `null`, `-1` or throw, Go returns a second boolean:
`strings.CutPrefix`, a map lookup `v, ok := m[k]`, and later type assertions and channel receives. Your
`parseCommand` follows the convention with its own `ok`.

### The tools are part of the language

`gofmt` ends style debates; it is why all Go code looks alike. `go vet` finds likely mistakes. `go doc` puts
the documentation in your terminal:

```sh
go doc strings.CutPrefix
go doc -src strings.Fields      # the source
go doc -all log/slog | less
```

Make it a habit: when the course names a standard library function, read its doc, and once per module read the
source of one. In GoLand that is Ctrl+B.

## Build

No new feature in this module.

1. **Code walk.** Go through `config.go` line by line with your tutor. For each line, say which rule from this
   module makes it legal or necessary. Three to answer for sure: why are there two `ctx`? Why does every error
   return say `config{}`, why not `nil`? What type does `http.MethodGet` have?
2. **A small step.** The User-Agent string sits in the middle of `fetchConfig`, and the Webkicks client will
   need it too. The Python bot has `VERSION` and `USER_AGENT` in `src/wkqb/__init__.py`. Give them a home.
   Typed or untyped constants, and does it matter here?

## Read

- Spec: [Declarations and scope](https://go.dev/ref/spec#Declarations_and_scope) and [Constants](https://go.dev/ref/spec#Constants). Notice how short they are.
- Go blog: [Constants](https://go.dev/blog/constants).
- Source: `go doc -src strings.CutPrefix`. Three lines; see how the two results are named.

## Check yourself

In your own words, in the journal:

1. Explain to a Java developer why Go has no `private`, and what does its job.
2. Three ways to say "this string setting has no value". One drawback of each.
3. `type cid string` versus `type cid = string`. For `func login(user, pass, cid string)`, which bug would the
   first one have caught?
4. When exactly does `:=` reuse a variable instead of creating one?
5. Why is `1 / 2` zero in `var f float64 = 1 / 2`, and what are two ways to get `0.5`?
