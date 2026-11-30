package report

import (
	"testing"

	"github.com/BTF-Kabir-2020/pomra/internal/scenario"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
)

func TestSummarizeAndDiff(t *testing.T) {
	a := Build([]scenario.Result{{
		Assertion: scenario.Assertion{Scenario: "forged"},
		Overall:   verdict.Overall{Code: verdict.Pass, ExitCode: 0, Message: "ok"},
		Verdicts:  []verdict.Item{{ID: "c", Code: verdict.Pass}},
	}, {
		Assertion: scenario.Assertion{Scenario: "duplicate_initial"},
		Overall:   verdict.Overall{Code: verdict.Fail, ExitCode: 2, Message: "dup"},
		Verdicts:  []verdict.Item{{ID: "c", Code: verdict.Fail}},
	}})
	card := Summarize(a)
	if card.Counts["fail"] != 1 || card.Score == 0 && card.Counts["n"] == 0 {
		t.Fatalf("%+v", card)
	}
	txt := card.Text()
	if !contains(txt, "Compliance Card") || !contains(txt, "forged") {
		t.Fatal(txt)
	}
	b := Build([]scenario.Result{{
		Assertion: scenario.Assertion{Scenario: "forged"},
		Overall:   verdict.Overall{Code: verdict.Fail, ExitCode: 2},
		Verdicts:  []verdict.Item{{ID: "c", Code: verdict.Fail}},
	}, {
		Assertion: scenario.Assertion{Scenario: "duplicate_initial"},
		Overall:   verdict.Overall{Code: verdict.Pass, ExitCode: 0},
		Verdicts:  []verdict.Item{{ID: "c", Code: verdict.Pass}},
	}})
	d := DiffAvsB(a, b)
	if !d.Regressed || len(d.NewFail) == 0 || len(d.Fixed) == 0 {
		t.Fatalf("%+v", d)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || stringIndex(s, sub) >= 0)
}
func stringIndex(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
