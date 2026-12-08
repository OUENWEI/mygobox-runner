# mygobox-runner

**English** | [中文](README_zh.md)

A small, opinionated Go API for running a static Linux binary inside
[`mygobox`](https://github.com/OUENWEI/mygobox).

The goal is a good first-run experience, not exposing every knob.

## Related project

- Core sandbox: [OUENWEI/mygobox](https://github.com/OUENWEI/mygobox)
- Official high-level API: this repository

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

## Features

- argv passed to the workload;
- stdin;
- one optional read-only data file at `/code.txt`;
- writable `/work` with seeded input files;
- collected output files;
- context cancellation;
- optional network namespace keep;
- normalized verdicts and wall-clock timing;
- unique cgroup/workspace names;
- safe defaults.

## Example with everything

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

res, err := r.RunContext(ctx, runner.Request{
    Binary:     "/path/to/static-binary",
    Args:       []string{"alpha", "beta"},
    Stdin:      strings.NewReader("from-stdin"),
    WorkDir:    true,
    InputFiles: map[string][]byte{"seed.txt": []byte("seed-data")},
    // AllowNetwork: true, // default false: new netns, no external route
})
if err != nil {
    // context.Canceled / context.DeadlineExceeded / setup errors
    panic(err)
}
for name, data := range res.WorkDirFiles {
    fmt.Println(name, string(data))
}
```

`WorkDir` is created at `/work` inside the sandbox. `InputFiles` keys are
relative paths. `Result.WorkDirFiles` contains regular files left under
`/work`, keyed by slash-separated relative path.

## Result

```go
type Result struct {
    Verdict      runner.Verdict
    Stdout       []byte
    Stderr       []byte
    CPUTime      time.Duration
    WallTime     time.Duration
    MemoryKB     uint64
    MaxRSSKB     int64
    WorkDirFiles map[string][]byte
}
```

A workload timeout, OOM, crash or cancellation is a `Result`, not a setup
error. A cancelled context also returns `context.Canceled` /
`context.DeadlineExceeded`.

## Verdicts

```text
success | timeout | memory_limit | output_limit | canceled | runtime_error | system_error | unknown
```

## Limits and defaults

| Setting | Default | Per-request override |
|---|---:|---|
| timeout | 2s | `Request.Timeout` |
| memory | 128 MiB | `Request.MemoryMB` |
| output per stream | 64 KiB | `Request.MaxOutputKB` |
| pids | 32 | `Request.PidLimit` |
| workdir input/output | 1 MiB | `Request.WorkDirLimitKB` |

## HTTP / Gin

This package is a library, not a server.

HTTP is intentionally out of scope: pair it with `net/http`, Gin, or whatever
your service already uses. The runner owns execution and results; routing,
auth, middleware, and deployment belong to your web layer.

## Current boundaries

- Linux with namespaces and cgroup v2;
- root;
- a **static** Linux binary as the workload;
- no non-root mode yet.

A non-root `New` fails immediately with `ErrNotRoot` and the current euid.

## License

MIT.