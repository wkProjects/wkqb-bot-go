# 10 · Packages and dependencies

**Go:** when a package earns its wall, package design, modules and versions, choosing a library
**Your code:** one flat `main` package, a `go.mod` without requirements
**Bot milestone:** cron schedules, KI patterns, maybe the first dependency · **Lab:** the `go` command itself

## Warm-up

1. A JSON key is missing. What happens to the struct field? And when the key is there with `null`?
2. What is the zero value of an `iota` enum, and why does that matter?
3. Explain in two sentences why a `bufio.Scanner` can wrap an HTTP body, a file and a string alike.
4. `for _, r := range "aß"`: what are `r` and the index in each round?
5. Which experiment in module 02 showed that a method call on a nil pointer is legal? Where did it crash?

## Predict, then run

No lab directory. The experiments are commands, run in the bot's directory. Predict each output first.

```sh
go list ./...                 # how many packages?
go list -m all                # how many modules?
go list -deps . | wc -l       # how many packages does your small program really contain?
go env GOMODCACHE GOPROXY GOFLAGS
go build -o /tmp/wkqb . && ls -l /tmp/wkqb && go version -m /tmp/wkqb
```

The third number is the surprise. `net/http` alone brings in a large part of the standard library.

## Concepts

### When to split a package

You've lived in one package for nine modules, and names like `parseConfig`, `parseCommand` and `parseLine`
show the cost: one namespace, so every name carries its topic. When prefixes pile up, a package is asking to
exist.

A package is worth its wall when at least one of these holds:

- **It protects something.** A type whose fields must only change through its methods. In one package,
  nothing stops any function from reaching in.
- **Its imports are a promise.** A `games` package that doesn't import `net/http` *can't* do I/O. The Python
  code promises this in a docstring; here the compiler would check it.
- **Two programs share it.** The Python project has two commands, the bot and the tracer.
- **You want its API to be readable by itself** with `go doc`.

And the costs: names must be exported and therefore designed, and packages can't import each other in a
circle. That last rule forces layers, which is usually a gift: events know nothing of the bot, the bot
nothing of the runner.

Conventions when you split:

- Short, lower-case names that say what's inside. No `util`, `common`, `helpers`, `models`.
- The package name is part of every call. `events.Parse` reads well, `events.ParseEvent` stutters.
- Split by responsibility, not by layer. `controller/service/repository` is a Spring shape; it would give you
  three packages that all change together.
- `internal/` is enforced: nothing outside the parent directory can import it. Good for everything in a
  program that isn't meant as a library—with one eye on `wkqb-web` (see below).
- Several commands live in `cmd/name/main.go` each.
- A doc comment starts with the name it documents. `go doc` shows exactly these.

A 4,000 line program in one package is not a problem to fix. Split when a reason from the list applies, and
do it as one pure refactoring with the tests green before and after.

### Looking ahead to `wkqb-web`

When `wkqb-web` is rewritten in Go later, the two projects will share four things that are duplicated across
PHP and Python today:

1. Webkicks account checks (`wkprojects/wkapi` in PHP versus `webkicks.py`),
2. the JSON wire contracts (`ExportedConfig`, `stats`, `points`, `ignored`),
3. cron validation and scheduling (`CronExpression.php` versus `cron.py`),
4. KI regex validation (`PythonRegex.php` versus the bot's matcher).

Two module layouts fit that future:

- **One repository and one `go.mod`**, with `cmd/wkqb-bot` and `cmd/wkqb-web` sharing `internal/` packages
  directly—no version bumps between the two.
- **Separate repositories and modules**, developed side by side with a **Go workspace** (`go work init
  ./wkqb-bot-go ./wkqb-web-go`; keep `go.work` uncommitted or repo-root) and a small exported package for
  the shared contracts and Webkicks client.

Keep `wkqb-bot-go` simple today, but notice which packages belong solely to a chat bot (`games`, `outbox`,
`runner`) and which ones define contracts both halves speak (`webkicks`, `cron`, wire types).

### Modules and versions

- `go get example.com/lib@v1.2.3` adds a requirement to `go.mod`. `go mod tidy` adds what the code needs and
  removes what it doesn't.
- `go.sum` holds checksums of what was downloaded. It is not a lock file. `go.mod` already fixes versions,
  because Go picks the **lowest** version that satisfies everyone's requirements ("minimal version
  selection"), not the newest. The same `go.mod` always builds the same code. Nothing changes until you
  change it.
- The **import path is the address**. There is no central registry like Packagist, Maven Central or PyPI.
  Downloads go through a proxy (`GOPROXY`) and are checked against a public checksum database.
- A new major version has a new path: `math/rand/v2`, `.../cron/v3`. Two majors can coexist in one build.
- Nothing runs on install. No post-install scripts, no plugins.
- Tools can be pinned in `go.mod` too: `go get -tool honnef.co/go/tools/cmd/staticcheck`, then
  `go tool staticcheck ./...`. Consider adding the `shadow` analyser
  (`golang.org/x/tools/go/analysis/passes/shadow/cmd/shadow`) or `golangci-lint` (`errcheck`, `shadow`) so the
  shadowed-`err` bug from module 01 is caught automatically.
- `govulncheck ./...` reports known vulnerabilities in the functions you actually call, which keeps its
  output short enough to read.

### Choosing a dependency

Your convention says standard library first, and discuss every dependency. A checklist for that discussion:

1. Does the standard library do it, perhaps less comfortably?
2. How much would you write yourself, and would you understand it better afterwards?
3. Is it maintained? When was the last release, how are issues handled?
4. What does it drag in? (`go mod graph` after a trial `go get`.)
5. Does it use cgo? Then the single static binary and easy cross-compiling are gone.
6. Licence.

Two real decisions are due. Both should be settled with data, not opinion.

**Cron.** The Python bot uses croniter: is an expression valid, and what is the next time after a given one,
in Europe/Berlin (`cron.py`). An expression that never fires, like `0 0 31 2 *`, is handled. wkqb-web
validates the same expressions in PHP before they reach the bot. Three implementations must agree on the
syntax. Options: a Go cron library (look at what exists, how it treats day-of-month together with day-of-week,
and what it returns for an expression that never fires), or your own parser for the five fields, which is
perhaps 150 lines and a very good exercise in table tests and fuzzing. The data: which expressions are in the
database today, and what does each candidate say about them compared with croniter?

**KI patterns.** Users write regular expressions in the web interface, in Python's syntax. Module 04 showed
what Go's `regexp` doesn't accept and what it reads differently. A backtracking engine as a dependency would
bring lookarounds back, and with them the need for a timeout. Check **both** sides before deciding:

1. **The database:** export existing `b_kireg` patterns, compile each with `regexp`, count rejections, and
   inspect the ones that compile with different semantics (`\w`, `\b`, `(?i)` with umlauts).
2. **`wkqb-web` during the transition:** read `../wkqb-web/src/Bot/PythonRegex.php` and `ConfigExporter.php`.
   Today PHP validates user regexes against Python's `re` rules—which **reject `\p{L}`** while **accepting
   lookarounds and backreferences**. If the bot switches to RE2 while `wkqb-web` still runs `PythonRegex`,
   users can save patterns the Go bot rejects and cannot save `\p{L}`. Factor that transition into your choice.

Write both decisions, with the numbers, into `AGENTS.md`.

## Build

1. **Schedules** (`cron.py`): a type that knows when it is next due. Missed runs fire once, not once per
   missed minute. Time comes in as a parameter.
2. **KI matching** (`bot.py`: `_match`, `_contains_word`): plain text that must match as a whole word, or a
   regex whose groups feed `$1` to `$9`. `_contains_word` uses lookarounds in Python; write it without.
3. **Tools**: staticcheck and govulncheck, pinned in `go.mod`, added to the "done when" checks.
4. **Packages**: decide now whether to split, and into what. If yes, do it before modules 11a and 11b make the
   core three times as large. If no, write down what would change your mind.

## Read

- [Organizing a Go module](https://go.dev/doc/modules/layout). Official and short.
- Go blog: [Package names](https://go.dev/blog/package-names).
- [Go Modules Reference](https://go.dev/ref/mod), the section on minimal version selection.
- Source: browse `$(go env GOROOT)/src/net/http`. One package, dozens of files, a few of them thousands of
  lines long. The standard library doesn't split early either.

## Check yourself

1. Give two reasons that would justify a `games` package, and the price you would pay.
2. Why doesn't Go need a lock file?
3. What does `internal/` do, and who enforces it?
4. You are about to add a dependency. Which questions do you ask first?
5. Why is "which regex library?" a question for the database and not for a blog post?
