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

- Done: command parsing, config from a file (`bot_id`, `command_sign`) and a URL, `log/slog`
  - `loadConfig(ctx, path, url)`: file wins over URL, empty counts as not set, URL fetch limited to 30 seconds, neither set is an error. Called from `main` with `context.Background()` and both `WKQB_CONFIG_*` variables.
- Course: module 01 done (`version` and `userAgent` constants live in `main.go`). Current: module 02, whose build step is step 6
- Next: step 6, see below

### Step 6: chat URL and credentials from the environment

What: in a new `chat.go`, parse `WK_CHATURL` into a `chatURL` (server + lower-case cid) and read `WK_USERNAME`/`WK_PASSWORD` into a `credentials` type, like Python's `ChatUrl`/`Credentials`/`from_env` in `../wkqb-bot/src/wkqb/webkicks.py`. No network yet; don't wire it into `main` yet.

Rules from the Python bot
- `parseChatURL`: trim whitespace; scheme must be `http` or `https`; host required; path must be exactly one segment (`.../mychat/` ok, `.../` and `.../a/b` not). The cid is lower-cased. No 3–20 character name-pattern check: Python doesn't do that, wkAPI does.
- `URL()` returns `server + "/" + cid` (no trailing slash).
- `fromEnv`: all three variables must be non-empty; the error names the missing ones, in the order `WK_CHATURL`, `WK_USERNAME`, `WK_PASSWORD`. Username is trimmed, password is not.
- Deliberate difference: keep types unexported (`chatURL`, `credentials`), like `config`.

Hints
- `net/url`'s `url.Parse` gives `Scheme`, `Host` and `Path`; most validation is yours. A method on a struct is `func (c chatURL) URL() string` — the receiver plays `self`, but is declared separately.
- Tests can set env with `t.Setenv(...)`, which restores the old value afterwards.

Tests: table for valid `parseChatURL` (whitespace, `MyChat` → `mychat`), table for invalid (`""`, no scheme, root only, nested path, `ftp://x/y`), `URL()` without trailing slash, `fromEnv` with all set and with missing variables.

Done when `go test ./...`, `go vet ./...` and `gofmt -l .` are clean.

- After that: the first real Webkicks request, `get_sid` (see `../../webkicks.md`, "Sessions")


### Decisions

- `LOGLEVEL` defaults to `INFO`, like the Python bot. `WARN` is accepted as well as `WARNING`.
- Log messages and errors are in English; constant message, data as attributes.
- Logging the bot ID is fine: only the developer can read the logs, and the pod name contains it anyway.

### Postponed

- Warn the user about invalid settings, such as the command sign. The Python bot does this.
- The remaining config fields; add them when a feature needs them.
- KI regexes are written by users. Go's `regexp` has no lookarounds or backreferences, so check the existing patterns before choosing a library.

### Concepts covered

Multiple returns, error wrapping, `errors.Is`, struct tags, zero values, slices, `switch`, table tests, `context`, `defer`, `httptest`
