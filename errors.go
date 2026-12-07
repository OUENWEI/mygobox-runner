package runner

import "errors"

var (
	// ErrNotRoot means the process cannot create the namespaces and cgroup
	// required by mygobox. Run the host program as root (or grant the needed
	// capabilities explicitly in a future release).
	ErrNotRoot = errors.New("mygobox-runner must run as root")

	// ErrInvalidRequest means the caller passed an unusable Request.
	ErrInvalidRequest = errors.New("invalid runner request")

	// ErrSandboxFailed means the core returned the System Error verdict.
	ErrSandboxFailed = errors.New("sandbox failed to start")
)
