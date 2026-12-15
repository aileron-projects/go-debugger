# dump error example

## About this example

This example shows how error dumps work.

## Prepare

```sh
git clone https://github.com/aileron-projects/go-debugger.git
cd go-debugger/examples/dump_err/
```

## Run without tag `dumperr`

Run the example without the tag.

```sh
go run ./main.go
```

It shows the `VALIDATION_ERROR` because `DumpErrAlways` does not require the tag.
It does not show the `HTTP_ERROR` because `DumpErr` requires the tag.

```txt
2026-08-01 11:21:38 [DEBUGGER][DUMPERR] dump error always
  | Caller: Pkg:main Func:main File:/path/to/go-debugger/examples/dump_err/main.go:36
  | ┌── Error: VALIDATION_ERROR: parameter must be number
  | (*main.MyError)(VALIDATION_ERROR: parameter must be number)
  | ┌── Stack Trace:
  | goroutine 1 [running]:
~~~ stack trace omitted ~~~
```

## Run with tag `dumperr`

Run the example with the tag.

```sh
go run -tags dumperr ./main.go
```

It shows both error dumps of `VALIDATION_ERROR` and `HTTP_ERROR`.

```txt
2026-08-01 11:26:21 [DEBUGGER][DUMPERR] dump error
  | Caller: Pkg:main Func:main File:/path/to/go-debugger/examples/dump_err/main.go:33
  | ┌── Error: HTTP_ERROR: request failed
  | (*main.MyError)(HTTP_ERROR: request failed)
  | ┌── Stack Trace:
  | goroutine 1 [running]:
~~~ stack trace omitted ~~~

2026-08-01 11:26:21 [DEBUGGER][DUMPERR] dump error always
  | Caller: Pkg:main Func:main File:/path/to/go-debugger/examples/dump_err/main.go:36
  | ┌── Error: VALIDATION_ERROR: parameter must be number
  | (*main.MyError)(VALIDATION_ERROR: parameter must be number)
  | ┌── Stack Trace:
  | goroutine 1 [running]:
~~~ stack trace omitted ~~~
```
