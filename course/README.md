# Go, learned by rebuilding wkQB

A course for one person: ten years of Java (mostly Spring Boot), fifteen of PHP, five of Python, and seven
commits of Go. At the end, `wkqb-bot-go` does everything the Python bot in `../wkqb-bot` does, runs in the same
pods, and you can explain every line of it.

You don't need to learn programming, so the course doesn't teach it. It teaches **Go's model**: what a value
is, who owns memory, how errors travel, how things run at the same time, and where each of these differs from
what your hands do by habit. Those differences are where the bugs and the understanding are.

## How you learn here

Each rule has a reason from research on learning. The reasons matter: when you're short of time, you'll know
what must not be skipped.

| Rule | Why it works |
| --- | --- |
| **You write the bot, with fading help.** Early on your tutor specifies types and steps; from module 04 you propose the Go types and rules first. | Producing an answer builds far stronger memory than reading one (generation effect), and fading scaffolding moves design judgement from the tutor to you. |
| **Predict, then run.** Every module starts with experiments in `lab/`. Write down what each will print before you run it. | A confident wrong prediction that gets corrected is remembered best (hypercorrection). It also shows exactly where your Java or PHP model misfires. |
| **Recall, don't reread.** Every session opens with 3–4 short recall prompts or a bug-spotting snippet, answered from memory. | Retrieving a fact strengthens it more than seeing it again (testing effect), and spotting bugs in code trains perceptual fluency alongside verbal knowledge. |
| **Spread it out.** Several sessions of 45 to 90 minutes a week beat one long Sunday. | Forgetting a little and then recalling at expanding intervals (~next session, ~1 week, ~3–4 weeks) is what makes memory durable (spacing). |
| **Explain it back.** Every module ends with questions you answer in your own words in `journal.md`. | Explaining forces the gaps into view (self-explanation). If you can't say it plainly, you don't have it yet. |
| **Compare, and note where the comparison breaks.** | New knowledge sticks to old knowledge. But a Go struct is not a class and a goroutine is not a thread; the modules say where each analogy ends. |
| **Mix old into new.** Build steps keep using earlier concepts in new places. | Switching between kinds of problems teaches you to recognise which tool fits (interleaving). The bot does this by itself. |
| **Read the standard library, and review buggy Go.** One stdlib piece per module, plus periodic "spot the bug" snippets. | The stdlib is the best worked example of idiomatic Go on your disk; reviewing flawed snippets trains your eyes to catch Java/PHP/Python habits. |
| **Solo work without any AI.** A first solo step in module 04, then full checkpoints after 08, 11b, 14 and 16. | The only honest test of what you can do alone. Starting with a small solo step early prevents relying on tutor scaffolding for months. |

What doesn't work, however productive it feels: reading ahead without building, watching talks, copying a
solution and "understanding" it afterwards, and long sessions when you're tired.

### One session

A module takes several sessions. Keep warm-ups capped at **5 minutes (3–4 items)** so most of every session goes into writing Go.

- **First session of a module:**
  1. **Warm-up** (5 min). Write answers to the module's warm-up questions from memory in `journal.md`, then ask your tutor to check the batch. Only missed recalls go on the missed list.
  2. **Lab** (10 to 15 min). For each experiment: read the code, write the prediction, run it. Only then read the module's explanation. (Wrong predictions here are normal—don't put them on the missed list.)
  3. **Concepts.** Read the section, with your own code open next to it.
  4. **Build.** One small step at a time, tests first where it fits, review at the end. Before porting a Python file, close it and sketch the Go types first. Rules are in `../AGENTS.md`.
  5. **Close** (5 min). Journal: what surprised you, and one thing you couldn't explain yet.
- **Continuing a module in later sessions:**
  1. **Spaced warm-up** (5 min). Your tutor picks 2 due items from the missed list plus 1–2 older-module questions or a "spot the bug" snippet.
  2. **Build & Close**, as above.

Don't start the next module before the current one's "Check yourself" questions are answered.

### The lab

`lab/` is a Go module of its own, so its deliberately broken code never fails the bot's checks.

```sh
cd course/lab
go run ./m03            # lists the experiments of module 03
go run ./m03 append     # runs one
```

Some experiments have commented lines with the question "does this compile?". Predict, then remove the comment
and see what the compiler says.

### Working with an agent

Start sessions in `wkqb-bot-go`, so `AGENTS.md` applies. Useful openers:

- "Module 03: warm-up." It checks your written warm-up in `journal.md` (or, in later sessions of a module, gives 3–4 spaced recall prompts).
- "Next step." It sets one build step (or, from module 04 on, asks for your Go design after you read the Python piece).
- "Hint." You get a hint, not the solution. Ask again for a bigger one.
- "Review." It reads your code, runs the checks and is strict.
- "Explain-back for module 03." You explain, it pokes holes.

## The map

Modules 01 to 08 mostly cover Go you have already typed. You used structs, contexts, slices and interfaces to
get steps 1 to 5 done, without anyone saying what they are. Part I goes back over that ground properly, and
each module still moves the bot forward.

| # | Module | Go | Bot milestone | Python source |
| --- | --- | --- | --- | --- |
| | **Part I: what you've already used** | | | |
| 01 | [Ground rules](01-ground-rules.md) | packages, visibility, declarations, zero values, constants, defined types, functions | code walk through what exists | |
| 02 | [Structs, pointers, methods](02-structs-pointers-methods.md) | value semantics, pointers, receivers, tags | step 6: chat URL and credentials | `webkicks.py` (top) |
| 03 | [Slices and maps](03-slices-maps.md) | slice headers, aliasing, nil, map rules | bot roles and levels, message counts | `bot.py` (`level`), `stats.py` |
| 04 | [Strings, runes, regexp](04-strings-runes-regexp.md) | bytes vs runes, case folding, RE2 | message shortening (first solo step), placeholders | `outbox.py` (`fit`), `tokens.py` |
| 05 | [Errors, defer, panic](05-errors-defer-panic.md) | error values, wrapping, `errors.Join`, cleanup | first Webkicks request: the session id | `webkicks.py` (`fetch_sid`) |
| 06 | [Interfaces and embedding](06-interfaces-embedding.md) | implicit interfaces, `io`/`io/fs`, type switches, no inheritance | stream lines, chat events | `stream.py`, `events.py` |
| 07 | [context, net/http, time](07-context-http-time.md) | cancellation, the HTTP client, clocks | Webkicks client, `config.go` audit, first `!ping` skeleton | `webkicks.py` |
| 08 | [Testing](08-testing.md) | subtests, fixtures, fuzzing, fakes, benchmarks, stack dumps | fake Webkicks server, recorded lines as tests | `tests/` |
| | **Part II: the pure core** | | | |
| 09 | [JSON and the settings](09-json-config.md) | reflection, custom decoding, enums | the full config, stats and points clients | `config.py`, `stats.py`, `points.py` |
| 10 | [Packages and dependencies](10-packages-dependencies.md) | package design, modules, `go.work`, choosing libraries | cron schedules, KI patterns, shared boundaries with `wkqb-web` | `cron.py`, `bot.py` (`_match`) |
| 11a | [The bot's core](11a-bot-core.md) | method values, closures, function types, wiring by hand | commands, greetings, KI, quotes, calendar | `bot.py` |
| 11b | [Games and points](11b-games.md) | generics, iterators, composition without inheritance | Hangman, Wordmix, Quiz, Zeitbombe, Heiße Kartoffel, points | `games.py`, `bot.py` |
| | **Part III: concurrency** | | | |
| 12 | [Goroutines and channels](12-goroutines-channels.md) | goroutines, channels, `select`, leaks | stream reader, the bot's event loop | `runner.py` (`_read`) |
| 13 | [Shared state](13-shared-state.md) | data races, `sync`, atomics, the race detector | the outbox | `outbox.py` |
| 14 | [Lifecycles](14-lifecycles.md) | context trees, signals, timers, `synctest` | sessions, reconnects, shutdown: the runner | `runner.py`, `__main__.py` |
| | **Part IV: production** | | | |
| 15 | [Shipping](15-production.md) | builds, containers, the runtime, profiling, CI | image, parity checks, the first real bot | `Dockerfile`, CI |
| 16 | [Retrospective and outlook](16-retrospective-outlook.md) | | a feature without a reference; the web interface next | |

Expect months, not weeks. The Python bot is 3,700 lines with 4,400 lines of tests, and the spacing is the point.

The order follows two things: what the bot needs next, and what Go concepts depend on. Everything without I/O
comes first (Parts I and II), because it can be tested without a network or a clock. The Python bot is built the
same way: `bot.py` and `games.py` do no I/O at all. Concurrency comes late on purpose. It is where your earlier
languages help least, and it is much easier when everything it coordinates already works.

The course is a plan. When a decision you take makes a later module wrong, change the module.

## Progress

- [x] 01 Ground rules
- [x] 02 Structs, pointers, methods
- [ ] 03 Slices and maps
- [ ] 04 Strings, runes, regexp, and first solo step
- [ ] 05 Errors, defer, panic
- [ ] 06 Interfaces and embedding
- [ ] 07 context, net/http, time, and walking skeleton
- [ ] 08 Testing, and checkpoint A
- [ ] 09 JSON and the settings
- [ ] 10 Packages and dependencies
- [ ] 11a The bot's core
- [ ] 11b Games and points, and checkpoint B
- [ ] 12 Goroutines and channels
- [ ] 13 Shared state
- [ ] 14 Lifecycles, and checkpoint C
- [ ] 15 Shipping
- [ ] 16 Retrospective and outlook

## Sources

Primary sources first. They are short, precise and current, which most tutorials are not.

- [The Go Programming Language Specification](https://go.dev/ref/spec). Readable in an evening; the modules point at sections.
- [Effective Go](https://go.dev/doc/effective_go). From 2009 and it shows (no generics, no modules), but the thinking is the language's.
- [Go FAQ](https://go.dev/doc/faq). The "why is it like this" answers.
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments). What reviewers say again and again.
- `go doc`, and the source it documents: `go doc -src strings.Fields`.
- The [release notes](https://go.dev/doc/devel/release). Your toolchain is Go 1.27; much writing about Go predates generics (1.18), `slog` (1.21), loop variable scoping (1.22), iterators (1.23) and `synctest` (1.25).

Books, if you want one beside the course:

- *Learning Go*, 2nd edition, Jon Bodner. For people who already program; closest to this course in spirit.
- *100 Go Mistakes and How to Avoid Them*, Teiva Harsanyi. Good once you've written some Go; many of the lab experiments are in it.
- *Concurrency in Go*, Katherine Cox-Buday. For Part III.
- *The Go Programming Language*, Donovan and Kernighan. From 2015, still the best prose about the core language.
