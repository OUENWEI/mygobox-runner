package runner

// Verdict is the normalized outcome of one run.
type Verdict string

const (
	VerdictSuccess  Verdict = "success"
	VerdictTimeout  Verdict = "timeout"
	VerdictMemory   Verdict = "memory_limit"
	VerdictOutput   Verdict = "output_limit"
	VerdictCanceled Verdict = "canceled"
	VerdictRuntime  Verdict = "runtime_error"
	VerdictSystem   Verdict = "system_error"
	VerdictUnknown  Verdict = "unknown"
)

// String returns the stable lowercase verdict used by logs and APIs.
func (v Verdict) String() string { return string(v) }

// OK reports whether the workload completed successfully.
func (v Verdict) OK() bool { return v == VerdictSuccess }

func normalizeVerdict(raw string) Verdict {
	switch raw {
	case "Success":
		return VerdictSuccess
	case "Time Limit Exceeded":
		return VerdictTimeout
	case "memory oom killed":
		return VerdictMemory
	case "Output Limit Exceeded":
		return VerdictOutput
	case "Canceled":
		return VerdictCanceled
	case "Runtime Error":
		return VerdictRuntime
	case "System Error":
		return VerdictSystem
	default:
		return VerdictUnknown
	}
}
