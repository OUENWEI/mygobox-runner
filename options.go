package runner

import (
	"fmt"
	"time"
)

const (
	defaultTimeout  = 2 * time.Second
	defaultMemoryMB = 128
	defaultOutputKB = 64
	defaultPidLimit = 32
	defaultCPUQuota = 100000
	minTimeout      = 10 * time.Millisecond
	maxTimeout      = time.Hour
	minMemoryMB     = 16
	maxMemoryMB     = 1 << 20
	minOutputKB     = 1
	maxOutputKB     = 1 << 20
	minPidLimit     = 2
	maxPidLimit     = 1024
)

// Option configures a Runner. Options are validated by New.
type Option func(*Runner) error

// WithTimeout sets the default wall-clock limit for Run calls.
func WithTimeout(d time.Duration) Option {
	return func(r *Runner) error {
		r.timeout = d
		return nil
	}
}

// WithMemoryLimitMB sets the default cgroup memory limit.
func WithMemoryLimitMB(mb int64) Option {
	return func(r *Runner) error {
		r.memoryMB = mb
		return nil
	}
}

// WithOutputLimitKB sets the default per-stream output cap.
func WithOutputLimitKB(kb int64) Option {
	return func(r *Runner) error {
		r.outputKB = kb
		return nil
	}
}

// WithPIDLimit sets the default cgroup pids.max value.
func WithPIDLimit(n uint64) Option {
	return func(r *Runner) error {
		r.pidLimit = n
		return nil
	}
}

func (r *Runner) validate() error {
	if r.timeout < minTimeout || r.timeout > maxTimeout {
		return fmt.Errorf("%w: timeout must be between %s and %s", ErrInvalidRequest, minTimeout, maxTimeout)
	}
	if r.memoryMB < minMemoryMB || r.memoryMB > maxMemoryMB {
		return fmt.Errorf("%w: memory must be between %d and %d MiB", ErrInvalidRequest, minMemoryMB, maxMemoryMB)
	}
	if r.outputKB < minOutputKB || r.outputKB > maxOutputKB {
		return fmt.Errorf("%w: output limit must be between %d and %d KiB", ErrInvalidRequest, minOutputKB, maxOutputKB)
	}
	if r.pidLimit < minPidLimit || r.pidLimit > maxPidLimit {
		return fmt.Errorf("%w: pid limit must be between %d and %d", ErrInvalidRequest, minPidLimit, maxPidLimit)
	}
	return nil
}

func (r *Runner) requestConfig(req Request) (time.Duration, int64, int64, uint64, error) {
	timeout := r.timeout
	if req.Timeout != 0 {
		timeout = req.Timeout
	}
	memory := r.memoryMB
	if req.MemoryMB != 0 {
		memory = req.MemoryMB
	}
	output := r.outputKB
	if req.MaxOutputKB != 0 {
		output = req.MaxOutputKB
	}
	pid := r.pidLimit
	if req.PidLimit != 0 {
		pid = req.PidLimit
	}
	if timeout < minTimeout || timeout > maxTimeout {
		return 0, 0, 0, 0, fmt.Errorf("%w: timeout must be between %s and %s", ErrInvalidRequest, minTimeout, maxTimeout)
	}
	if memory < minMemoryMB || memory > maxMemoryMB {
		return 0, 0, 0, 0, fmt.Errorf("%w: memory must be between %d and %d MiB", ErrInvalidRequest, minMemoryMB, maxMemoryMB)
	}
	if output < minOutputKB || output > maxOutputKB {
		return 0, 0, 0, 0, fmt.Errorf("%w: output limit must be between %d and %d KiB", ErrInvalidRequest, minOutputKB, maxOutputKB)
	}
	if pid < minPidLimit || pid > maxPidLimit {
		return 0, 0, 0, 0, fmt.Errorf("%w: pid limit must be between %d and %d", ErrInvalidRequest, minPidLimit, maxPidLimit)
	}
	return timeout, memory, output, pid, nil
}
