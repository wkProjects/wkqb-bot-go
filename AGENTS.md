# wkqb-bot-go

A reimplementation of [wkqb-python](https://github.com/wkProjects/wkqb-python) in Go, with a learning purpose.
The Python version is usually checked out at `../wkqb-bot`, and `../AGENTS.md` describes the whole project.

## Working together

The developer is learning Go and writes the code himself. He knows PHP, Python and Java concepts, so compare with those where it helps.

- Give one small step at a time: what to build, why, and what "done" means.
- Fade scaffolding across the course:
  - Modules 01–03: specify types, signatures, Python rules, and test cases.
  - Modules 04–07: state the behavioural goal (or point to the Python file); let him extract the rules, propose the Go types, receivers and zero values, and list edge cases before coding.
  - Modules 09+: agree on boundaries first, then let him drive whole slices.
- Before porting a Python file, ask for a brief Go design first (with the Python file closed) so porting doesn't become line-by-line transliteration.
- Don't give the solution unless asked; offer hints first. Complete examples are fine for new concepts and boilerplate.
- Go deep on concepts and syntax when they first appear.
- Don't waste his time with repetitive labour.
- Don't edit source files or commit unless asked.
- Look up the Python bot's behaviour before setting a task, and state its rules in the task. Point out deliberate differences.

## Course

`course/README.md` is the curriculum and explains the method; `course/NN-*.md` are its modules. `course/journal.md` is the developer's learning journal. `course/lab/` holds the experiments, as a Go module of its own that the bot's checks don't cover.

- Steps come from the current module's "Build" section. Keep stating (or, from module 04 on, checking his reading of) the Python rules, as above.
- Keep warm-ups to **3–4 items (≤ 5 minutes)** so sessions get to building quickly:
  - First session of a module: check his written answers to the module's warm-up in `course/journal.md` in one batch (skip items that duplicate due missed-list entries, and count overlapping answers toward them).
  - Later sessions of the same module: pull 2 due items from `journal.md`'s missed list plus 1–2 questions reaching back several modules (`N-3`, `N-6`) or a short "spot the bug" snippet.
- Missed list rules: only add items missed during **retrieval** (warm-ups, explain-backs, or recurring bugs in reviews), never wrong pre-lesson lab predictions. Graduate items across three expanding intervals (`[ ]` → `[1]` next session → `[2]` ~1 week later → `[x]` ~3–4 weeks later, recording the last-tested date).
- Don't explain a lab experiment before he has predicted and run it.
- A module is done when its "Check yourself" is answered in his words. Then update the status below and the progress list in `course/README.md`.
- At the solo step (module 04) and checkpoints (modules 08, 11b, 14, 16) he works alone. Don't help until he asks for the review.
- The course is a plan: when a decision makes a module wrong, change the module and say so.

## Reviews

- Read the current files, then run `go test ./...`, `go vet ./...` and `gofmt -l .`.
- Be honest and strict. Put bugs first, then missing tests, then style, and say which points are optional.
- Call out non-idiomatic code and explain the idiomatic way.
- Missing tests are a blocker, unless explicitly acknowledged. For bugs, write a failing test first.
- Check `git status` before a commit: GoLand stages new files when they are created, so later edits may be unstaged.

## Conventions

- Standard library first; discuss every new dependency.
- One flat `main` package until there is a reason to split it.
- Return errors with context (`fmt.Errorf("read config: %w", err)`). Either log or return an error, not both. Only `main` exits.
- No blank lines after {, before }, or between a call and its error check
- Tests use only `testing`, with `got`/`want`: tables for the same check on different data, separate functions otherwise.
- Test names: `TestParseConfigInvalidJSON` (function, then case).

## Status

- Done: command parsing, config from a file (`bot_id`, `command_sign`) and a URL, `log/slog`, chat URL & credentials (`chatURL`, `credentials`, `parseChatURL`, `URL()`, `fromEnv` in `chat.go`)
  - `loadConfig(ctx, path, url)`: file wins over URL, empty counts as not set, URL fetch limited to 30 seconds, neither set is an error. Called from `main` with `context.Background()` and both `WKQB_CONFIG_*` variables.
- Course: modules 01–02 done. Current: module 03 (Slices and maps)
- Next: step 7, see below

### Step 7: message counts (`stats.py`: `Kind`, `Counts`)

What: in a new `stats.go`, define the 16 message kinds and an unexported `counts` accumulator with `add`, `take` and `giveBack`, matching Python's `Kind` and `Counts` in `../wkqb-bot/src/wkqb/stats.py`. Leave the HTTP `report` function for module 09, and leave concurrency safety for module 13 (note in a doc comment on `counts` that it is not safe for concurrent use).

Rules from the Python bot
- `messageKind` (`type messageKind string`) with constants for all 16 values from `stats.py` / `wkqb-web`'s `MessageCounts::KINDS`: `"custom_command"`, `"system"`, `"quote"`, `"points"`, `"hangman"`, `"wordmix"`, `"quiz"`, `"timebomb"`, `"potato"`, `"unknown_command"`, `"ki"`, `"other"`, `"login"`, `"own"`, `"own_quote"`, `"own_calendar"`.
- `add(kind messageKind, n int)`: adds `n` to the running total for `kind` (Go has no default parameter `n = 1`; callers pass `1` or you can decide if a helper earns its keep).
- `take() map[messageKind]int`: returns the counts collected so far and resets the internal counter to empty. Returns a non-nil empty map (`map[messageKind]int{}`) when nothing was counted (a nil map marshals to JSON `null`, which `wkqb-web`'s `/api/stats.php` rejects with 400). Mutating the returned map afterwards must not corrupt `counts`.
- `giveBack(failed map[messageKind]int)`: **adds** each entry in `failed` back into the current counts (Python's `Counter.update` adds, it does not overwrite counts recorded while the report was in flight).
- Zero value or constructor (`newCounts()`): make sure a fresh `counts` doesn't panic on a nil map write!

Tests (`stats_test.go`): `take()` on a fresh `counts` is non-nil and empty (`got != nil && len(got) == 0`); `add` accumulates per kind; `take` returns totals and resets the next `take` to empty; mutating the map returned by `take` doesn't change `counts`; `giveBack` sums failed counts onto new counts added in the meantime.

Done when `go test ./...`, `go vet ./...` and `gofmt -l .` are clean.

- After that: step 8 (bot roles and levels from `bot.py`, completing module 03), then module 04 (`fit` message shortening + placeholders), then module 05 (`get_sid`).


### Decisions

- `LOGLEVEL` defaults to `INFO`, like the Python bot. `WARN` is accepted as well as `WARNING`.
- Log messages and errors are in English; constant message, data as attributes.
- Logging the bot ID is fine: only the developer can read the logs, and the pod name contains it anyway.
- `parseChatURL` validates `cid` with wkapi's canonical 3–20 char rule (`^[a-z0-9][a-z0-9_-]{1,18}[a-z0-9]$`), while keeping `http`/`https` and any non-empty host so `httptest.NewServer` works through `fromEnv`.

### Postponed

- Hide `credentials.password` when formatting/logging (`fmt.Stringer` / `slog.LogValuer` in modules 06 and 15).
- Warn the user about invalid settings, such as the command sign. The Python bot does this.
- The remaining config fields; add them when a feature needs them.
- KI regexes are written by users. Go's `regexp` has no lookarounds or backreferences, so check the existing patterns before choosing a library.

### Concepts covered

Multiple returns, error wrapping, `errors.Is`, struct tags, zero values, value vs pointer semantics, methods & receivers, closures, `regexp.MustCompile`, `net/url`, `t.Setenv`, slices, `switch`, table tests, `context`, `defer`, `httptest`
