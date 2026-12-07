package runner

import (
	"errors"
	"testing"
	"time"
)

func TestNormalizeVerdict(t *testing.T) {
	cases := map[string]Verdict{
		"Success":               VerdictSuccess,
		"Time Limit Exceeded":   VerdictTimeout,
		"memory oom killed":     VerdictMemory,
		"Output Limit Exceeded": VerdictOutput,
		"Canceled":              VerdictCanceled,
		"Runtime Error":         VerdictRuntime,
		"System Error":          VerdictSystem,
		"something else":        VerdictUnknown,
	}
	for raw, want := range cases {
		if got := normalizeVerdict(raw); got != want {
			t.Errorf("normalizeVerdict(%q)=%q, want %q", raw, got, want)
		}
	}
}

func TestResultOK(t *testing.T) {
	if !(Result{Verdict: VerdictSuccess}).OK() {
		t.Fatal("success should be OK")
	}
	if (Result{Verdict: VerdictTimeout}).OK() {
		t.Fatal("timeout must not be OK")
	}
}

func TestOptionValidation(t *testing.T) {
	r := &Runner{timeout: 2 * time.Second, memoryMB: 128, outputKB: 64, pidLimit: 32, workDirKB: 1024}
	if err := r.validate(); err != nil {
		t.Fatal(err)
	}
	r.timeout = 0
	if !errors.Is(r.validate(), ErrInvalidRequest) {
		t.Fatal("zero timeout should be invalid")
	}
}

func TestWorkDirLimitValidation(t *testing.T) {
	r := &Runner{timeout: 2 * time.Second, memoryMB: 128, outputKB: 64, pidLimit: 32, workDirKB: 1024}
	if err := r.validate(); err != nil {
		t.Fatal(err)
	}
	r.workDirKB = 0
	if !errors.Is(r.validate(), ErrInvalidRequest) {
		t.Fatal("zero workdir limit should be invalid")
	}
}
