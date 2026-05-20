# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`modernc.org/tk9.0` is a CGo-free, cross-platform GUI toolkit for Go — a Go binding to Tcl/Tk 9.0 that does **not** require a C compiler or system-installed Tcl/Tk libraries. Shared libraries are embedded in the binary and extracted to the user's cache directory at runtime. There is no `import "C"` anywhere.

## Common commands

```sh
make test            # go test -vet=off -v -timeout 24h -count=1
make editor          # full local build cycle: regen, gofmt, build core + vnc + themes/azure
make demo            # cd _examples && go run demo.go
make examples        # run every example under _examples/ in parallel (visual smoke test)
make build_all_targets   # cross-compile + cross-test-compile for every supported GOOS/GOARCH
make xvfb            # run tests headless on Xvfb (DISPLAY=:6060, MODERNC_BUILDER=1)
make work            # set up a fresh go.work pointing at this dir
```

Run a single test:
```sh
go test -vet=off -v -timeout 24h -count=1 -run TestParseList
go test -vet=off -v -timeout 24h -count=1 -re 'menu\.go'   # filter TestExamples by example filename regex
```

`TestExamples` only runs when `MODERNC_BUILDER` is set (it builds and launches every `_examples/*.go`).

Regenerate `generated.go` (the bulk of the public API, derived from Tcl/Tk man pages):
```sh
go run generator.go
```
`generated.go` is committed — do not hand-edit it; modify `generator.go` and regenerate.

## Architecture

**Two backend implementations, selected by build tag (mutually exclusive per target):**

- `tk_purego.go` (`linux/{amd64,arm64}`, `darwin/*`, `freebsd/*`, `openbsd/amd64`) — calls into embedded Tcl/Tk shared libraries via [ebitengine/purego](https://github.com/ebitengine/purego). Shared libs ship as `embed/<goos>/<goarch>/lib.zip` and extract to `~/.cache/modernc.org/` on first use.
- `tk_ccgo.go` (`linux/{386,arm,loong64,ppc64le,riscv64,s390x}`) — uses Tcl/Tk transpiled to Go via `modernc.org/ccgo` (no shared library extraction; everything is statically linked Go code via `modernc.org/libtcl9.0` and `modernc.org/libtk9.0`).
- `tk_windows.go` + `tk_windows_{386,amd64,arm64}.go` — purego-based, DLLs embedded per-arch under `embed/windows/<arch>/`.

`widgetproxy_purego.go` / `widgetproxy_ccgo.go` / `widgetproxy_windows.go` follow the same split.

The shared, target-independent code lives in `tk.go` (the dispatcher, event loop, options-pattern machinery, parseList, error handling) and `generated.go` (widget constructors and options). `tk_purego.go` and `tk_ccgo.go` both expose the same internal surface: `eval`, `evalv`, `lazyInit`, `Finalize`, `malloc`/`free`, plus an event-queue plumbing for cross-goroutine event delivery.

**Threading constraint:** Tcl/Tk must be used from the single goroutine that called `runtime.LockOSThread` before first use. `Initialize()` forces lazy init; otherwise init runs on first Tk API call. `TestMain` runs on a different goroutine than `Test*` functions — tests that touch Tk call `Initialize()` first. See `doc.go` section "OS thread".

**Options pattern:** widget constructors take variadic `Opt` arguments — see `b := Button(Txt("Hello"), OverRelief("flat"))`. Each `Opt` is a function-shaped value whose `optionString(*Window)` produces the Tcl `-flag value` fragment.

**Renamed identifiers** (to avoid Go name clashes between widget and option of the same name):
`Button`/`Btn`, `Label`/`Lbl`, `Menu`/`Mnu`, `Message`/`Msg`, `Text`/`Txt`.

**Error model:** `ErrorMode` is `PanicOnError` by default (errors panic with a stack trace). Set to `CollectErrors` to accumulate into the global `Error` variable via `errors.Join` — the package is single-goroutine, so a global is acceptable here.

**Init is lazy.** Importing the package does nothing observable. The first Tk call (or an explicit `Initialize()`) extracts embedded libs, mounts them via Tcl `zipfs`, and creates the root `App` window. `Finalize()` (called from `TestMain` and on shutdown) tears it down.

**Extensions and themes** are pluggable subsystems with parallel designs:
- `extensions.go` — `RegisterExtension` / `InitializeExtension`. Extensions in `extensions/` (autoscroll, ctext, eval, ntext, tablelist, themedetector) self-register in their `init()`.
- `themes.go` — `RegisterTheme` / `ActivateTheme`. Themes live under `themes/` (currently `themes/azure`). `TK9_THEME` env var sets default.

**Debug logging:** build with `-tags=tk.dmesg` to enable per-process tracing of every Tcl command evaluated. The trace file path is printed to stderr at startup. See `dmesgon.go` / `dmesgoff.go` and the "Debugging" section in `doc.go`.

## Build-tag flags

- `tk.dmesg` — enable verbose Tcl-eval tracing to a temp file.
- `-gcflags="github.com/ebitengine/purego/internal/fakecgo=-std"` — required for FreeBSD builds with `CGO_ENABLED=0`.
- On Windows, link with `-ldflags -H=windowsgui` to suppress the console window.

## Where shared libraries come from

The `lib_*` Make targets (`lib_win64`, `lib_win32`, `lib_winarm64`, `lib_linux_ccgo`, `lib_linux_purego`, `lib_darwin`, `lib_freebsd`, `lib_openbsd`) download Tcl/Tk/Img tarballs (URLs at the top of `Makefile`), build the shared libraries, zip them into `embed/<goos>/<goarch>/lib.zip`, and regenerate the SHA256 manifest in `tk_<goos>_<goarch>.go` via `internal/shasig.go`. Windows libs are cross-compiled from Linux/amd64 using mingw.

## Repo conventions

- `_examples/` is purposefully prefixed with `_` so `go build ./...` skips it; each file is `package main` with a `main()` and is built/run individually.
- `internal/autogen/` holds builder-generated artifacts; do not edit by hand.
- The `replace` directive in `go.mod` points `ebitengine/purego` at the `gitlab.com/cznic/purego` fork — keep it.
- Most exported docs in `generated.go` are derived from upstream Tcl/Tk man pages and are not always 100% accurate for the Go API. See `doc.go` "Notes".
