# mygobox-runner

[English](README.md) | **中文**

一个面向 [`mygobox`](https://github.com/OUENWEI/mygobox) 的小型、官方风格 Go API。

目标是把常见执行需求变得简单：

- 自动处理 cgroup、workspace、launcher 和清理；
- 默认值合理；
- 错误信息可行动；
- 执行层归执行层，HTTP 交给用户自己搭配 `net/http` 或 Gin。

## 相关项目

- 核心沙盒：[OUENWEI/mygobox](https://github.com/OUENWEI/mygobox)
- 官方高层 API：本仓库

## 安装

```bash
go get github.com/OUENWEI/mygobox-runner
```

需要：

- Linux；
- namespaces 和 cgroup v2；
- root；
- 静态 Linux 二进制作为 workload。

## 快速开始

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
        panic(err) // 包含清楚的 root/euid 提示
    }

    res, err := r.Run(runner.Request{
        Binary: "/path/to/static-binary",
    })
    if err != nil {
        panic(err)
    }

    fmt.Println(res.Verdict, res.WallTime)
    fmt.Print(string(res.Stdout))
}
```

运行宿主程序需要 root：

```bash
sudo go run ./examples/basic /path/to/static-binary
sudo go run ./examples/basic -stdin "hello" /path/to/static-binary
```

## 已支持

- 向 workload 传 argv；
- stdin；
- 一个只读数据文件，挂载到 `/code.txt`；
- 可写 `/work`，支持种子输入文件；
- 收集 `/work` 下的输出文件；
- `RunContext` 取消；
- 可选保留宿主网络 namespace；
- 统一 verdict；
- 墙钟、CPU、内存、峰值 RSS；
- 自动生成唯一 cgroup/workspace 名称；
- 默认值集中管理；
- 非 root 时尽早报错。

## 完整示例

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

res, err := r.RunContext(ctx, runner.Request{
    Binary:     "/path/to/static-binary",
    Args:       []string{"alpha", "beta"},
    Stdin:      strings.NewReader("from-stdin"),
    WorkDir:    true,
    InputFiles: map[string][]byte{"seed.txt": []byte("seed-data")},
    // AllowNetwork: true, // 默认 false：新 netns，无外网
})
if err != nil {
    panic(err)
}

fmt.Print(string(res.Stdout))
for name, data := range res.WorkDirFiles {
    fmt.Println(name, string(data))
}
```

### `/work` 语义

- 沙盒内路径为 `/work`；
- `InputFiles` 的 key 是**相对路径**，拒绝绝对路径和 `..`；
- `Result.WorkDirFiles` 返回 `/work` 下的普通文件；
- key 是斜杠分隔的相对路径；
- 不跟随符号链接；
- 输入和输出总量默认上限 **1 MiB**。

## API

### 构造

```go
func New(opts ...Option) (*Runner, error)
```

默认值：

| 设置 | 默认值 |
|---|---:|
| 超时 | 2s |
| 内存 | 128 MiB |
| 单流输出 | 64 KiB |
| pids | 32 |
| workdir 输入/输出 | 1 MiB |

### Option

```go
WithTimeout(d time.Duration)
WithMemoryLimitMB(mb int64)
WithOutputLimitKB(kb int64)
WithPIDLimit(n uint64)
WithWorkDirLimitKB(kb int64)
```

### 执行

```go
func (r *Runner) Run(req Request) (Result, error)
func (r *Runner) RunContext(ctx context.Context, req Request) (Result, error)
```

### Request

```go
type Request struct {
    Binary         string
    Args           []string
    Stdin          io.Reader
    DataPath       string
    WorkDir        bool
    InputFiles     map[string][]byte
    WorkDirLimitKB int64
    AllowNetwork   bool
    Timeout        time.Duration
    MemoryMB       int64
    MaxOutputKB    int64
    PidLimit       uint64
}
```

`Run` 使用 `context.Background()`；需要取消时使用 `RunContext`。

### Result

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

### Verdict

```text
success
timeout
memory_limit
output_limit
canceled
runtime_error
system_error
unknown
```

## 错误语义

以下情况返回 `error`：

- 非 root；
- 参数无效；
- 二进制不存在或是目录；
- 数据文件是目录；
- 沙盒启动失败。

以下情况返回 `Result`，不返回 error：

- workload 超时；
- OOM；
- 输出超限；
- workload 崩溃。

context 取消也是 `Result`（`VerdictCanceled`），但会**同时**返回 `context.Canceled` 或 `context.DeadlineExceeded`。

`RunContext` 被取消时：

```go
res.Verdict == runner.VerdictCanceled
err == context.Canceled
// 或 context.DeadlineExceeded
```

这会真正通过 cgroup kill 停止沙盒，不是提前返回但进程继续跑。

## 默认网络

默认 `AllowNetwork=false`，workload 在新的 network namespace 中运行，没有外网路由。

只有明确需要时才设置：

```go
res, err := r.Run(runner.Request{
    Binary:       "/path/to/binary",
    AllowNetwork: true,
})
```

## 示例

```text
examples/basic     最小调用 + stdin
examples/features  argv + stdin + /work + 输入/输出文件
```

## 测试

```bash
go test ./...
go vet ./...
```

当前测试覆盖：

- verdict 映射；
- Result.OK；
- option 校验；
- workdir 上限校验。

完整执行需要 root 和特权环境，不在普通单元测试中自动运行。

## HTTP / Gin

这个包是库，不是 HTTP 服务。

HTTP 故意不在范围内：请搭配 `net/http`、Gin 或你现有的服务框架使用。runner 只负责执行和结果；路由、鉴权、中间件和部署属于你的 Web 层。

## 当前边界

- Linux-only；
- root-only；
- workload 必须是静态 Linux 二进制；
- 还没有非 root 模式；
- 不支持多租户队列/调度。

这些是首版 API 的明确边界。

## 许可

MIT。