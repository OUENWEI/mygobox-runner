// Package runner is the small, opinionated façade over mygobox.
//
// It hides cgroup names, workspace paths, launcher plumbing, output buffers and
// verdict strings. Callers provide a static Linux binary and receive a
// structured result.
package runner

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"time"

	engine "github.com/OUENWEI/mygobox/sandbox"
	"github.com/OUENWEI/mygobox/sandbox/public"
)

// Runner is safe for concurrent use. Its fields are immutable after New.
type Runner struct {
	timeout  time.Duration
	memoryMB int64
	outputKB int64
	pidLimit uint64
}

var runSeq atomic.Uint64

// Request describes one execution. Zero values inherit Runner defaults.
type Request struct {
	// Binary is an absolute or relative path to a static Linux executable.
	Binary string

	// Stdin, when non-nil, is connected to the workload's standard input.
	Stdin io.Reader

	// DataPath, when set, is exposed read-only inside the sandbox at /code.txt.
	// It is one file, not a directory.
	DataPath string

	// Timeout overrides the Runner default for this call.
	Timeout time.Duration

	// MemoryMB overrides the Runner default for this call.
	MemoryMB int64

	// MaxOutputKB overrides the per-stream output cap for this call.
	MaxOutputKB int64

	// PidLimit overrides the cgroup pids.max value for this call.
	PidLimit uint64
}

// Result is a completed sandbox run. A non-successful workload is still a
// Result; usage and setup failures are returned as errors.
type Result struct {
	Verdict  Verdict
	Stdout   []byte
	Stderr   []byte
	CPUTime  time.Duration
	WallTime time.Duration
	MemoryKB uint64
	MaxRSSKB int64
}

// OK reports whether the workload exited successfully.
func (r Result) OK() bool { return r.Verdict.OK() }

// New returns a Runner with safe defaults:
//
//	timeout 2s, memory 128 MiB, output 64 KiB, pids 32.
//
// New intentionally requires root. The alternative would be to fail later,
// after partially constructing a sandbox, with a much less useful error.
func New(opts ...Option) (*Runner, error) {
	if os.Geteuid() != 0 {
		return nil, fmt.Errorf("%w (current euid=%d; try running the host program with sudo)", ErrNotRoot, os.Geteuid())
	}
	r := &Runner{
		timeout:  defaultTimeout,
		memoryMB: defaultMemoryMB,
		outputKB: defaultOutputKB,
		pidLimit: defaultPidLimit,
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(r); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
		}
	}
	if err := r.validate(); err != nil {
		return nil, err
	}
	return r, nil
}

// Run executes req and waits for it to finish.
//
// Run does not expose context cancellation yet: the core owns the process and
// its timeout. Use Request.Timeout or WithTimeout for bounded execution.
func (r *Runner) Run(req Request) (Result, error) {
	timeout, memory, output, pid, err := r.requestConfig(req)
	if err != nil {
		return Result{}, err
	}
	if strings.TrimSpace(req.Binary) == "" {
		return Result{}, fmt.Errorf("%w: Binary is required", ErrInvalidRequest)
	}
	info, err := os.Stat(req.Binary)
	if err != nil {
		return Result{}, fmt.Errorf("%w: binary %q: %v", ErrInvalidRequest, req.Binary, err)
	}
	if info.IsDir() {
		return Result{}, fmt.Errorf("%w: binary %q is a directory", ErrInvalidRequest, req.Binary)
	}
	if req.DataPath != "" {
		dataInfo, err := os.Stat(req.DataPath)
		if err != nil {
			return Result{}, fmt.Errorf("%w: data path %q: %v", ErrInvalidRequest, req.DataPath, err)
		}
		if dataInfo.IsDir() {
			return Result{}, fmt.Errorf("%w: data path %q is a directory (one file only)", ErrInvalidRequest, req.DataPath)
		}
	}

	name := fmt.Sprintf("mgr_%d_%d_%d", os.Getpid(), time.Now().UnixNano(), runSeq.Add(1))
	cfg := public.SandboxConfig{
		Name:           name,
		CodePath:       req.DataPath,
		Stdin:          req.Stdin,
		TimeLimitMs:    timeout.Milliseconds(),
		MemoryLimitMB:  memory,
		CPUQuota:       defaultCPUQuota,
		OutputLimitKB:  output,
		PidLimit:       pid,
		EnableNetwork:  false,
		DisableSeccomp: false,
		DisableUserNS:  false,
	}

	started := time.Now()
	core := engine.RunSandbox(cfg, req.Binary)
	wall := time.Since(started)
	result := Result{
		Verdict:  normalizeVerdict(core.Verdict),
		Stdout:   core.Stdout,
		Stderr:   core.Stderr,
		CPUTime:  core.TimeUsed,
		WallTime: wall,
		MemoryKB: core.MemoryUsed,
		MaxRSSKB: core.MaxRSSKB,
	}
	if result.Verdict == VerdictSystem {
		msg := strings.TrimSpace(string(result.Stderr))
		if msg == "" {
			msg = string(core.Verdict)
		}
		return result, fmt.Errorf("%w: %s", ErrSandboxFailed, msg)
	}
	return result, nil
}
