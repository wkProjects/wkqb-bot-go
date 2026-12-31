# 16 · Retrospective and outlook

The bot runs. This module makes sure what you learned stays, tests it once more without a net, and looks at
what the web interface will add.

## Look back

1. **Your first Go.** `git show 01ca6f2:config.go` and the first version of `command.go`. Read them as a
   reviewer. Write down what you would say to their author. Then fix what is still in the code.
2. **The missed list.** Go through every item in the journal's missed list, from memory. What is still shaky
   goes into your calendar: one month, three months, six months from now. Ten minutes each time. This is the
   spacing rule applied to the whole course.
3. **One page.** Write "Go for the developer I was a year ago": the ten differences from Java, PHP and Python
   that cost you the most time, each with the one sentence that would have saved it. From memory first, then
   check it against the journal. Keep it: it is the summary nobody else could write, and the best thing to
   reread before starting the next Go project.
4. **How you learned.** Which parts of the method worked for you, which didn't? Predictions, warm-ups,
   explain-backs, the checkpoints. The next course should be built from this answer.

## Final checkpoint: a feature without a reference

The project description lists **polls** among wkQB's features. The Python bot has none. Design and build them
alone: the commands, the rules, the state, the texts, what the settings need (and so what wkqb-web would have
to export), tests. No tutor until it is done; then the strictest review you can ask for.

Everything else in the bot was a port, with Python code saying what was right. This isn't, so it tests
whether you can use Go for something of your own.

A smaller alternative: `wkqb-tracer`, the Python project's second command. It would be the reason to have
`cmd/` and shared packages, and it needs the trace hook in the Webkicks client.

## Staying current

Go releases twice a year, in February and August. Reading the release notes takes half an hour, and it also
makes you recall what you know. Much of what this course teaches as normal (`slog`, iterators, `synctest`,
`errors.AsType`) didn't exist a few releases ago.

When something in Go surprises you later, do what the lab taught you: write the smallest program that shows
it, predict, run.

## Outlook: the web interface

Rebuilding wkqb-web in Go is the next course, and it should be written when you get there, with what you now
know about how you learn. You already have more of it than it seems: you wrote an HTTP server (the fake
Webkicks), JSON APIs from the client's side, and the bot is the web interface's main consumer.

What it will add, with what you'd compare it to:

| Topic | In Go | You know it as |
| --- | --- | --- |
| Shared contracts with the bot | one module (`cmd/wkqb-bot`, `cmd/wkqb-web`) or `go.work` | Composer packages (`wkapi`, `web-core`) |
| Routing and handlers | `net/http`, `ServeMux` patterns, `http.Handler` | Spring controllers, the PHP front controller |
| Middleware | `func(http.Handler) http.Handler` | servlet filters, interceptors |
| HTML | `html/template`, which escapes by context | Twig, Thymeleaf |
| Forms, validation, CSRF | by hand, plus `http.CrossOriginProtection` | Spring validation, Symfony forms |
| Sessions, passwords, bot secrets | cookies; `golang.org/x/crypto` (including `nacl/secretbox` for `b_sodium_pw` and legacy `password_version` upgrades) | Spring Security, `$_SESSION`, `ext-sodium` |
| Database | `database/sql` (`BeginTx`, nullable columns), a MySQL driver, plain SQL or `sqlc` | JPA and Spring Data, PDO |
| Migrations & CLI cron jobs | subcommands (`SuperviseBots`, `UpdateBots`, `CleanupBots`) + a small migration runner | Symfony Console (`bin/console`), Flyway |
| Static files in the binary | `embed` + `io/fs` | the resources folder |
| Kubernetes & GHCR | ~150 lines of typed `net/http` JSON (`Pod`, `Secret`, `resourceVersion`, OCI digests)—not the huge `k8s.io/client-go` SDK | `Kubernetes/Client.php`, `ImageRegistry.php` |
| Images & PoW challenges | `image/gif` (palette swap for Hangman GIFs), `crypto/hmac` + `crypto/sha256` (Altcha) | `HangmanImage.php`, `altcha-org/altcha` |
| Request-scoped data | `ctx.Value`, at last | request scope, `ThreadLocal` |
| Graceful shutdown | `http.Server.Shutdown(ctx)` | the container does it |
| Metrics | a handler that writes text | Actuator, the current `/metrics` page |

Two differences will shape that course. Go has no framework that decides the structure for you; the standard
library gives you parts, and you choose how to put them together. And there is no ORM culture: most Go
programs write SQL. Both will feel like missing comfort at first.

A book for that stretch, when you get there: *Let's Go* and *Let's Go Further* by Alex Edwards.
