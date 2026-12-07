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

## 已处理

- 自动生成唯一 cgroup/workspace 名称；
- 超时、内存、输出、pids 默认值；
- stdin；
- 一个只读数据文件，挂载到 `/code.txt`；
- 统一 verdict；
- 墙钟时间；
- 可读的配置错误。

## 暂不支持

- 向 workload 传 argv；
- 可写 workdir / 输出文件收集；
- context 取消（超时由 core 控制）；
- 网络；
- 非 root 运行。

这些是首版 API 的明确边界，不是隐藏行为。

## 结果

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

超时、崩溃、OOM 都是 `Result`；无效参数、非 root、启动失败才是 `error`。

## 默认值

| 设置 | 默认值 | 单次覆盖 |
|---|---:|---|
| 超时 | 2s | `Request.Timeout` |
| 内存 | 128 MiB | `Request.MemoryMB` |
| 单流输出 | 64 KiB | `Request.MaxOutputKB` |
| pids | 32 | `Request.PidLimit` |

## 许可

MIT。
