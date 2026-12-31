# 15 · Shipping

**Go:** the build, static binaries, containers, the runtime under limits, the garbage collector, profiling, CI
**Bot milestone:** the image, parity with the Python bot, the first real bot on Go
**Python source:** `Dockerfile`, `.github/workflows/`, and wkqb-web's `src/Kubernetes/BotManifests.php` · **Lab:** `go run ./m15` (`build`, `memory`, `escape`)

## Warm-up

1. Who must wait for a goroutine, and how does that goroutine learn it should stop?
2. Shutdown code makes a request with the process context after SIGTERM. What happens, and what is the fix?
3. Why does a struct with a `sync.Mutex` need pointer receivers?
4. `time.LoadLocation("Europe/Berlin")` works on your machine. What does it need, and where might that be missing?
5. What exit status does a Go panic produce, and what do 0 and 1 mean to wkqb-web?

## Predict, then run

- `build`: what does a binary know about itself? Then build it with the `-ldflags` line from the top of
  `lab/m15/main.go` and run it again.
- `memory`: how many kilobytes does the runtime take from the operating system before your code does anything?
  Guess before you look. Then compare with the Python bot's pod.
- `escape`: two functions create a `point`. Which one allocates? Then ask the compiler, with the `-gcflags=-m`
  line from the same comment, and find "moved to heap".

## Concepts

### The build

`go build` produces one executable with everything in it: your code, the dependencies, the runtime, the
garbage collector. There is no interpreter to install and no virtual environment. Compare the Python
`Dockerfile`, which needs uv, a locked environment, precompiled bytecode and an init process.

- `CGO_ENABLED=0` makes the binary fully static: no C library needed, so it runs in an empty image.
- `GOOS` and `GOARCH` cross-compile. Building for `linux/arm64` on your machine is one variable.
- `-trimpath` removes your local paths from the binary. `-ldflags "-s -w"` drops debug tables to make it
  smaller.
- A version can be stamped in: `-ldflags "-X main.version=..."` sets a string variable (lab `build`). The
  toolchain also records build information itself: `go version -m ./binary`.

### The container

A static binary can run `FROM scratch`. Then find out what your program quietly expected from an operating
system:

- **Certificates.** HTTPS to Webkicks and to wkqb.de needs root certificates. An empty image has none, and
  every request fails with an unknown authority.
- **Time zones.** `time.LoadLocation` needs the database. Either the image has it, or the binary carries it:
  importing `time/tzdata` embeds it. Note that the pod sets `TZ=Europe/Berlin`; find out what Go does with it.
- **A user.** The manifest runs the container as user 65534 with a read-only file system and all capabilities
  dropped. That needs no `/etc/passwd`, only a program that doesn't write files.
- **A shell.** There is none to `exec` into. Debugging happens from outside.

A minimal base image that includes certificates and time zone data is the middle way. Whatever you choose, pin
it by digest and let Dependabot update it, as the Python `Dockerfile` does, and for the same reason: nothing
should change in the published image without a commit.

The Python image starts through `tini`. Find out why it needed that, and whether a Go program that handles
SIGTERM itself and starts no child processes still does.

### The runtime under limits

Each bot pod gets at most half a CPU and 64 MB, and requests 5 millicores and 32 MB. Hundreds of them share
one machine. This is where the rewrite pays off or doesn't, so measure it.

- **CPUs.** The runtime decides how many goroutines run at the same instant (`GOMAXPROCS`). Since Go 1.25 it
  reads the container's CPU limit. Lab `memory` shows the value; run it inside a limited container too.
- **Memory.** Go's garbage collector runs concurrently with your program, doesn't move objects, and pauses for
  well under a millisecond. By default it lets the heap double before collecting again (`GOGC=100`). It
  doesn't know about your pod's limit unless you tell it: `GOMEMLIMIT` is a soft ceiling under which it works
  harder instead of growing. Set it somewhat below the pod's limit.
- **Allocation is what costs.** The collector's work grows with how much you allocate. Lab `escape`: a value
  whose address leaves the function is moved to the heap; one that stays is free. This is why Go code passes
  small structs by value. Know it, and don't act on it without a measurement. A chat bot that handles a line
  every few seconds has no performance problem.

To measure: `GODEBUG=gctrace=1` prints every collection; `go test -bench . -benchmem` and
`testing.AllocsPerRun` count allocations; `go test -cpuprofile` and `-memprofile` with `go tool pprof` show
where time and memory go. A running program can expose the same through `net/http/pprof`.

Write the numbers into the journal: memory in use and start-up time, Python pod against Go pod. The comment
in the manifest gives the Python start-up time.

### Logs and privacy

The Python bot logs chat lines only at DEBUG and removes passwords, session ids and stream tokens from what
it logs (`redaction.py`), because of wkqb.de's privacy policy. Carry that over deliberately. In `slog` the
places for it are `LogValue` on your own types and `ReplaceAttr` on the handler. Before switching the output
format to JSON, check `../wkqb-web/src/Bot/BotLog.php` and `Kubernetes/Client.php` to verify whether
`wkqb-web` ever reads pod stdout/stderr logs or writes `system_logs` itself.

### CI

The Python repository's `ci.yml` is the template: checks first, and only code that passed becomes an image.
The Go checks are `gofmt -l .` (must print nothing), `go vet ./...`, `go test -race ./...`, staticcheck and
govulncheck. Its other workflows (zizmor, CodeQL) and Dependabot apply here as well, with `gomod` as the
ecosystem.

### Parity and switching over

The goal was a bot that does everything the Python bot does. Show it:

1. **Replay.** `../wkqb-bot/traces/` holds everything real sessions received, chunk by chunk. Feed the
   recorded chunks to both parsers and compare the events. Differences are either bugs or decisions; each gets
   a line in `AGENTS.md`.
2. **Side by side.** Run the Go bot with a test account in a test chat, next to the Python one, and go through
   the features.
3. **From wkqb-web's side.** Pod labels and exit statuses (`BotManifests.php`, `BotPod.php`), the stats
   report, the points API, the ignore list: unchanged.
4. **One bot at a time.** wkqb-web chooses a bot's image by a tag stored per bot
   (`BotManifests::image()`). Find out whether that gives you a way to move a single bot to the Go image and
   back, without changing wkqb-web.
5. **The way back** is part of the plan: what do you change to return a bot to Python, and how long does it take?

## Build

1. A `Dockerfile` with a build stage and a minimal final image. Run it locally with the manifest's
   restrictions: read-only file system, user 65534, 64 MB.
2. The CI workflow.
3. The replay comparison, as a test or a small tool.
4. A test bot in a real chat for a few days, through at least one nightly maintenance at 04:30.
5. The numbers, and the decision to switch.

## Read

- [A Guide to the Go Garbage Collector](https://go.dev/doc/gc-guide). Long and worth it; has `GOMEMLIMIT` explained with pictures.
- [Diagnostics](https://go.dev/doc/diagnostics): what tools exist for which question.
- Go blog: [Profiling Go Programs](https://go.dev/blog/pprof).
- `go help build` and `go help buildmode`, once, from top to bottom.

## Check yourself

1. What does a Go binary contain, and what three things does it still expect from its surroundings?
2. What do `GOMAXPROCS` and `GOMEMLIMIT` control, and why do containers make both matter?
3. What decides whether a value lives on the stack or the heap, and why should you care only a little?
4. How do you show that the Go bot behaves like the Python bot?
5. How do you move one bot to Go, and how do you move it back?
