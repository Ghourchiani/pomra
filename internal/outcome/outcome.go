// Package outcome is LEGACY (prototype shell verify-cmd delta helper).
// Superseded by internal/evidence + internal/verdict. Do not extend.
package outcome

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Verdict is the CI-facing result of an outcome check.
type Verdict string

const (
	Pass              Verdict = "PASS"
	FailDuplicate     Verdict = "FAIL_DUPLICATE"
	FailLost          Verdict = "FAIL_LOST"
	FailVerifyCmd     Verdict = "FAIL_VERIFY_CMD"
	FailBadSignature  Verdict = "FAIL_BAD_SIGNATURE"
	FailProviderLogic Verdict = "FAIL_PROVIDER"
)

// Result is returned to the CLI / CI.
type Result struct {
	Verdict        Verdict `json:"verdict"`
	UniqueEvents   int     `json:"unique_events"`
	Deliveries     int     `json:"deliveries"`
	Acks2xx        int     `json:"acks_2xx"`
	Before         int64   `json:"side_effect_before"`
	After          int64   `json:"side_effect_after"`
	Delta          int64   `json:"side_effect_delta"`
	ExpectedDelta  int64   `json:"expected_delta"`
	Message        string  `json:"message"`
	ExitCode       int     `json:"exit_code"` // 0 pass, 2 unsafe, 1 tool error
}

// Evaluate compares observed side-effect delta with unique successful events.
// This is the invariant that should still matter in 2–5 years:
// at-least-once delivery must not become at-least-once money movement.
func Evaluate(uniqueEvents, deliveries, acks2xx int, before, after int64) Result {
	delta := after - before
	expected := int64(uniqueEvents)
	r := Result{
		UniqueEvents:  uniqueEvents,
		Deliveries:    deliveries,
		Acks2xx:       acks2xx,
		Before:        before,
		After:         after,
		Delta:         delta,
		ExpectedDelta: expected,
	}

	switch {
	case delta > expected:
		r.Verdict = FailDuplicate
		r.ExitCode = 2
		r.Message = fmt.Sprintf(
			"duplicate processing: %d unique events caused side-effect delta %d (deliveries=%d acks=%d)",
			uniqueEvents, delta, deliveries, acks2xx,
		)
	case delta < expected && acks2xx >= uniqueEvents:
		r.Verdict = FailLost
		r.ExitCode = 2
		r.Message = fmt.Sprintf(
			"lost events: acked %d unique events but side-effect delta is %d",
			uniqueEvents, delta,
		)
	default:
		r.Verdict = Pass
		r.ExitCode = 0
		r.Message = fmt.Sprintf(
			"PASS: %d unique events → side-effect delta %d",
			uniqueEvents, delta,
		)
	}
	return r
}

// RunVerifyCmd executes a shell command expected to print a single integer
// (e.g. SQL count). Used as the side-effect witness.
func RunVerifyCmd(command string) (int64, error) {
	if strings.TrimSpace(command) == "" {
		return 0, fmt.Errorf("empty verify-cmd")
	}
	out, err := exec.Command("sh", "-c", command).CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("verify-cmd failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	s := strings.TrimSpace(string(out))
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("verify-cmd did not print int: %q", s)
	}
	return n, nil
}
