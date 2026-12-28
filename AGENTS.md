# wkqb-bot-go

A reimplementation of [wkqb-python](https://github.com/wkProjects/wkqb-python) in Go, with a learning purpose.
The Python version is usually checked out at `../wkqb-bot`, and `../CLAUDE.md` describes the whole project.

## Working together

The developer is learning Go and writes the code himself. He knows PHP, Python and Java concepts, so compare with those where it helps.

- Give one small step at a time: what to build, why, and what "done" means.
- Don't give the solution unless asked; offer hints first. Complete examples are fine for new concepts and boilerplate.
- Go deep on concepts and syntax when they first appear.
- Don't waste his time with repetitive labour.
- Don't edit source files or commit unless asked.
- Look up the Python bot's behaviour before setting a task, and state its rules in the task. Point out deliberate differences.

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

- Done: command parsing, config from a file (`bot_id`, `command_sign`), `log/slog`, `fetchConfig` (not used by `main` yet)
- Next: step 5b, see below
- After that: discuss the next step, probably the Webkicks connection (see `../../webkicks.md`)

### Step 5b: choose between file and URL

What: change loadConfig to loadConfig(ctx context.Context, path, url string) (config, error), and pass it both environment variables from main.

Rules from the Python bot
- If WKQB_CONFIG_FILE is set, it wins, even if the URL is set too.
- Otherwise, WKQB_CONFIG_URL is fetched, with a 30-second limit.
- If neither is set, the error is neither WKQB_CONFIG_URL nor WKQB_CONFIG_FILE is set.
- An empty value counts as not set.

Hints
- Set the timeout inside loadConfig, around the fetch. !reload will use the same function later and then gets the limit too.
- Contexts form a tree: context.WithTimeout(ctx, ...) creates a child of the one you received. It ends when its own time is up or when the parent is cancelled, whichever comes first.
- In main, start with context.Background(), the root of that tree.
- For the error without a cause, use errors.New, as there's nothing to wrap.
- switch without a value works like an if/else if chain: switch { case x != "": ... }. Both forms are fine here.
- os.Exit skips deferred calls. That's one more reason to keep defer cancel() out of main.

Tests: cover file only, URL only, both set, and neither set. t.TempDir() gives you a directory that's deleted after the test; combine it with filepath.Join and os.WriteFile. For "both set", let the two sources return different bot IDs.

Done when the tests are green and both of these work:

python -m http.server 8000 --bind 127.0.0.1   # in a second terminal, in this folder
WKQB_CONFIG_URL=http://127.0.0.1:8000/config.json go run .
go run .   # shows the "neither ... nor ..." error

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
