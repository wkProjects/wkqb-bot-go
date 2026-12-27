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
- Tests use only `testing`, with `got`/`want`: tables for the same check on different data, separate functions otherwise.
- Test names: `TestParseConfigInvalidJSON` (function, then case).

## Status

- Done: command parsing, config from a file (`bot_id`, `command_sign`)
- Done: `log/slog`
- Next: config over HTTP (`WKQB_CONFIG_URL`)