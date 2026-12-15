<!-- markdownlint-disable MD013 MD033 MD041 -->

<div align="center">

[![Release](https://img.shields.io/github/v/release/aileron-projects/go-debugger?sort=semver)](https://github.com/aileron-projects/go-debugger/releases)
[![Reference](https://pkg.go.dev/badge/github.com/aileron-projects/go-debugger.svg)](https://pkg.go.dev/github.com/aileron-projects/go-debugger)
[![Test](https://github.com/aileron-projects/go-debugger/actions/workflows/test.yaml/badge.svg)](https://github.com/aileron-projects/go-debugger/actions/workflows/test.yaml)
[![Wiki](https://img.shields.io/badge/-DeepWiki-grey?logo=github)](https://deepwiki.com/aileron-projects/go-debugger)
[![Insights](https://img.shields.io/badge/-OSS%20Insights-grey?logo=github)](https://deps.dev/go/github.com%2Faileron-projects%2Fgo-debugger)

</div>

# go-debugger

**Lightweight debugging utilities for Go.**

Dump objects and errors with caller information, and switch them on/off with build tags.
Debug calls can be left in the code: without the build tags, `Dump` and `DumpErr` do nothing.

## Features

- **Object dumps** — pretty-printed via [go-spew](https://github.com/davecgh/go-spew), enabled with `-tags dump`.
- **Error dumps** — error details plus stack trace, enabled with `-tags dumperr`.
- **Caller info** — every dump includes package, `file:line` and function. `file:line` can be opened directly from most IDEs.
- **Configurable output** — stdout, stderr, temp files or discard, via environment variables.
- **Package filtering** — output dumps only from specific packages.
- **Stack frame helpers** — `CallerFrame`, `CallerFrames`, `FrameLocation`, `FramesLocations`.

## Installation

```sh
go get github.com/aileron-projects/go-debugger
```

## Quick Start

```go
package main

import (
    "io"

    "github.com/aileron-projects/go-debugger"
)

func main() {
    debugger.Dump("current value", map[string]int{"a": 1})
    debugger.DumpErr("unexpected error", io.EOF)
}
```

```sh
go run -tags dump,dumperr .   # dumps enabled
go run .                      # dumps are no-op
```

## Usage

### Object dumps

| Function                     | Build tag required |
| ---------------------------- | ------------------ |
| `Dump(msg, a...)`            | `dump`             |
| `DumpTo(w, msg, a...)`       | `dump`             |
| `DumpAlways(msg, a...)`      | none               |
| `DumpAlwaysTo(w, msg, a...)` | none               |

```go
val := struct {
    foo int
    bar string
}{foo: 123, bar: "bar"}

debugger.Dump("this is an example.", val)

// 2026-08-01 11:38:47 [DEBUGGER][DUMP] this is an example.
//   | Caller: Pkg:main Func:main File:/path/to/myapp/main.go:42
//   | ┌── args[0]
//   | (struct { foo int; bar string }) {
//   |  foo: (int) 123,
//   |  bar: (string) (len=3) "bar"
//   | }
```

The format can be customized through `debugger.DumpConfig` ([spew.ConfigState](https://pkg.go.dev/github.com/davecgh/go-spew/spew#ConfigState)).

### Error dumps

| Function                           | Build tag required |
| ---------------------------------- | ------------------ |
| `DumpErr(msg, errs...)`            | `dumperr`          |
| `DumpErrTo(w, msg, errs...)`       | `dumperr`          |
| `DumpErrAlways(msg, errs...)`      | none               |
| `DumpErrAlwaysTo(w, msg, errs...)` | none               |

```go
debugger.DumpErr("this is an example.", io.EOF)

// 2026-08-01 11:49:40 [DEBUGGER][DUMPERR] this is an example.
//   | Caller: Pkg:main Func:main File:/path/to/myapp/main.go:36
//   | ┌── Error: EOF
//   | (*errors.errorString)(EOF)
//   | ┌── Stack Trace:
//   | goroutine 1 [running]:
//   | ...
```

The format can be customized through `debugger.DumpErrConfig`.

### Stack frames

```go
loc := debugger.FrameLocation(debugger.CallerFrame(0))
fmt.Println(loc.String()) // Pkg:main Func:main File:/path/to/myapp/main.go:10
```

`File` is the source file path reported by the Go runtime.
It is an absolute path, or a path starting with the module path when built with `-trimpath`.

## Configuration

### Build tags

| Tag       | Effect                             |
| --------- | ---------------------------------- |
| `dump`    | Enables `Dump` and `DumpTo`.       |
| `dumperr` | Enables `DumpErr` and `DumpErrTo`. |

### Environment variables

| Variable                       | Description                                                              |
| ------------------------------ | ------------------------------------------------------------------------ |
| `GO_DEBUGGER_DUMP_OUTPUT`      | Output of object dumps: `stdout` (default), `stderr`, `file`, `discard`. |
| `GO_DEBUGGER_DUMP_PACKAGES`    | Comma-separated import paths of packages to dump. Empty means all.       |
| `GO_DEBUGGER_DUMPERR_OUTPUT`   | Output of error dumps: `stdout` (default), `stderr`, `file`, `discard`.  |
| `GO_DEBUGGER_DUMPERR_PACKAGES` | Comma-separated import paths of packages to dump. Empty means all.       |

Output values are case-insensitive.
With `file`, a new file `go-dump-*.log` / `go-dumperr-*.log` is created in the system temp directory at program start.
Package filters must match the full import path (e.g. `github.com/foo/bar`); use `main` for the main package.

> [!WARNING]
> An unknown output value causes a panic at program start, even when built without the build tags.

```sh
GO_DEBUGGER_DUMP_OUTPUT=stderr GO_DEBUGGER_DUMP_PACKAGES=main go run -tags dump .
```

## Docs & Examples

- GoDoc: <https://pkg.go.dev/github.com/aileron-projects/go-debugger>
- [example_test.go](./example_test.go)
- Object dumps: [examples/dump/](./examples/dump/)
- Error dumps: [examples/dump_err/](./examples/dump_err/)
