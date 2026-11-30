package scenario

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
)

// InconclusiveOf builds a non-PASS result for soft/hard failures (never panics).
func InconclusiveOf(a Assertion, id, msg string) Result {
	item := verdict.Item{ID: id, Code: verdict.Inconclusive, Message: msg}
	ev := evidence.Bundle{
		Schema:     evidence.Schema,
		RunID:      uuid.NewString(),
		ScenarioID: a.Scenario,
		Subject:    a.Subject,
	}
	return Result{
		Assertion: a,
		Evidence:  ev,
		Verdicts:  []verdict.Item{item},
		Overall:   verdict.Combine([]verdict.Item{item}),
	}
}

func recoverResult(a Assertion, res *Result) {
	if r := recover(); r != nil {
		*res = InconclusiveOf(a, "engine", fmt.Sprintf("internal panic recovered: %v", r))
	}
}
