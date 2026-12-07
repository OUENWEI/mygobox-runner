# mygobox-runner

一个面向 `mygobox` 的小型、官方风格 Go API。目标是把常见调用变得简单，而不是暴露所有参数。

## 安装

```bash
go get github.com/OUENWEI/mygobox-runner
```

## 快速开始

```go
r, err := runner.New(
    runner.WithTimeout(2*time.Second),
    runner.WithMemoryLimitMB(64),
)
if err != nil {
    panic(err)
}

res, err := r.Run(runner.Request{
    Binary: "/path/to/static-binary",
})
if err != nil {
    panic(err)
}
fmt.Println(res.Verdict, res.WallTime)
fmt.Print(string(res.Stdout))
```

宿主程序需要 root：

```bash
sudo go run ./examples/basic /path/to/static-binary
sudo go run ./examples/basic -stdin "hello" /path/to/static-binary
```

## 已支持

- 向 workload 传 argv；
- stdin；
- 一个只读数据文件，挂载到 `/code.txt`；
- 可写 `/work`，支持种子输入文件；
- 收集输出文件；
- context 取消；
- 可选保留网络 namespace；
- 统一 verdict 和墙钟时间；
- 自动唯一 cgroup/workspace 名称；
- 安全默认值。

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
for name, data := range res.WorkDirFiles {
    fmt.Println(name, string(data))
}
```

`/work` 位于沙盒内，`InputFiles` 的 key 是相对路径。  
`Result.WorkDirFiles` 返回 `/work` 下保留的普通文件，key 是斜杠分隔的相对路径。

## 结果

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

超时、OOM、崩溃、取消都是 `Result`；context 取消同时返回 `context.Canceled` 或 `context.DeadlineExceeded`。

## 默认值

| 设置 | 默认值 | 单次覆盖 |
|---|---:|---|
| 超时 | 2s | `Request.Timeout` |
| 内存 | 128 MiB | `Request.MemoryMB` |
| 单流输出 | 64 KiB | `Request.MaxOutputKB` |
| pids | 32 | `Request.PidLimit` |
| workdir 输入/输出 | 1 MiB | `Request.WorkDirLimitKB` |

## 当前边界

- Linux namespaces + cgroup v2；
- root；
- workload 必须是静态 Linux 二进制；
- 还没有 HTTP/服务层；
- 还没有非 root 模式。

非 root 调用 `New` 会立即返回 `ErrNotRoot` 和当前 euid。

## 许可

MIT。
