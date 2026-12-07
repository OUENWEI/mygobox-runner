# mygobox-runner

A small, opinionated Go API for running a static Linux binary inside
[`mygobox`](https://github.com/OUENWEI/mygobox).

The goal is a good first-run experience, not exposing every knob.

## Install

```bash
go get github.com/OUENWEI/mygobox-runner
```

## Quick start

```go
package main

import (
    "fmt"
    "time"

    "github.com/OUENWEI/mygobox-runner"
)

func main() {
    r, err := runner.New(
        runner.WithTimeout(2*time.Second),
        runner.WithMemoryLimitMB(64),
    )
    if err != nil {
        panic(err) // includes a clear root/euid message
    }

    res, err := r.Run(runner.Request{Binary: "/path/to/static-binary"})
    if err != nil {
        panic(err)
    }
    fmt.Println(res.Verdict, res.WallTime)
    fmt.Print(string(res.Stdout))
}
```

Run the host program as root:

```bash
sudo go run ./examples/basic /path/to/static-binary
sudo go run ./examples/basic -stdin "hello" /path/to/static-binary
```

## Stdin and a read-only data file

```go
res, err := r.Run(runner.Request{
    Binary: "/path/to/static-binary",
    Stdin:  strings.NewReader("hello\n"),
    DataPath: "/path/to/input.txt", // exposed as /code.txt
})
```

`DataPath` is one file, not a directory. A writable workdir is not part of
this first API.

## What it handles

- unique cgroup/workspace names;
- defaults for timeout, memory, output and pids;
- stdin;
- one optional read-only data file at `/code.txt`;
- normalized verdicts;
- wall-clock timing;
- readable setup errors.

## What it does not handle yet

- passing argv to the workload;
- writable workdir or output-file collection;
- context cancellation (the core owns the process and timeout);
- network access;
- non-root operation.

These are deliberate omissions in the first API, not hidden behavior. A
timeout is a `Result`, not an error; a missing binary or a non-root caller is
an error with an actionable message.

## Requirements

- Linux with namespaces and cgroup v2;
- root;
- a **static** Linux binary as the workload.

A non-root `New` fails immediately with `ErrNotRoot` and the current euid.

## Result

```go
type Result struct {
    Verdict  runner.Verdict
    Stdout   []byte
    Stderr   []byte
    CPUTime  time.Duration
    WallTime time.Duration
    MemoryKB uint64
    MaxRSSKB int64
}
```

`Run` returns an error for invalid requests and setup failures. A workload that
times out or crashes is a `Result`, not an error.

## Verdicts

```text
success | timeout | memory_limit | output_limit | runtime_error | system_error | unknown
```

## Limits and defaults

| Setting | Default | Per-request override |
|---|---:|---|
| timeout | 2s | `Request.Timeout` |
| memory | 128 MiB | `Request.MemoryMB` |
| output per stream | 64 KiB | `Request.MaxOutputKB` |
| pids | 32 | `Request.PidLimit` |

## License

MIT.
