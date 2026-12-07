package runner

import (
	"fmt"
	"time"
)

const (
	defaultTimeout   = 2 * time.Second
	defaultMemoryMB  = 128
	defaultOutputKB  = 64
	defaultPidLimit  = 32
	defaultWorkDirKB = 1024
	defaultCPUQuota  = 100000
	minTimeout       = 10 * time.Millisecond
	maxTimeout       = time.Hour
	minMemoryMB      = 16
	maxMemoryMB      = 1 << 20
	minOutputKB      = 1
	maxOutputKB      = 1 << 20
	minPidLimit      = 2
	maxPidLimit      = 1024
	minWorkDirKB     = 1
	maxWorkDirKB     = 1 << 20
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

// WithWorkDirLimitKB sets the total input/output cap for the optional /work
// directory. The default is 1 MiB.
func WithWorkDirLimitKB(kb int64) Option {
	return func(r *Runner) error {
		r.workDirKB = kb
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
	if r.workDirKB < minWorkDirKB || r.workDirKB > maxWorkDirKB {
		return fmt.Errorf("%w: workdir limit must be between %d and %d KiB", ErrInvalidRequest, minWorkDirKB, maxWorkDirKB)
	}
	return nil
}

type limits struct {
	timeout   time.Duration
	memoryMB  int64
	outputKB  int64
	pidLimit  uint64
	workDirKB int64
}

func (r *Runner) requestLimits(req Request) (limits, error) {
	l := limits{
		timeout:   r.timeout,
		memoryMB:  r.memoryMB,
		outputKB:  r.outputKB,
		pidLimit:  r.pidLimit,
		workDirKB: r.workDirKB,
	}
	if req.Timeout != 0 {
		l.timeout = req.Timeout
	}
	if req.MemoryMB != 0 {
		l.memoryMB = req.MemoryMB
	}
	if req.MaxOutputKB != 0 {
		l.outputKB = req.MaxOutputKB
	}
	if req.PidLimit != 0 {
		l.pidLimit = req.PidLimit
	}
	if req.WorkDirLimitKB != 0 {
		l.workDirKB = req.WorkDirLimitKB
	}
	if l.timeout < minTimeout || l.timeout > maxTimeout {
		return limits{}, fmt.Errorf("%w: timeout must be between %s and %s", ErrInvalidRequest, minTimeout, maxTimeout)
	}
	if l.memoryMB < minMemoryMB || l.memoryMB > maxMemoryMB {
		return limits{}, fmt.Errorf("%w: memory must be between %d and %d MiB", ErrInvalidRequest, minMemoryMB, maxMemoryMB)
	}
	if l.outputKB < minOutputKB || l.outputKB > maxOutputKB {
		return limits{}, fmt.Errorf("%w: output limit must be between %d and %d KiB", ErrInvalidRequest, minOutputKB, maxOutputKB)
	}
	if l.pidLimit < minPidLimit || l.pidLimit > maxPidLimit {
		return limits{}, fmt.Errorf("%w: pid limit must be between %d and %d", ErrInvalidRequest, minPidLimit, maxPidLimit)
	}
	if l.workDirKB < minWorkDirKB || l.workDirKB > maxWorkDirKB {
		return limits{}, fmt.Errorf("%w: workdir limit must be between %d and %d KiB", ErrInvalidRequest, minWorkDirKB, maxWorkDirKB)
	}
	return l, nil
}
