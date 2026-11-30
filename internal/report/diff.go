package report

import (
	"fmt"
	"strings"

	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
)

// DiffResult compares two reports by scenario id (regression view).
type DiffResult struct {
	AOverall   string   `json:"a_overall"`
	BOverall   string   `json:"b_overall"`
	NewFail    []string `json:"new_fail"`
	Fixed      []string `json:"fixed"`
	StillFail  []string `json:"still_fail"`
	NewInc     []string `json:"new_inconclusive"`
	ClearedInc []string `json:"cleared_inconclusive"`
	Unchanged  []string `json:"unchanged_pass,omitempty"`
	OnlyA      []string `json:"only_in_a,omitempty"`
	OnlyB      []string `json:"only_in_b,omitempty"`
	Regressed  bool     `json:"regressed"`
}

func codesByScenario(r Report) map[string]verdict.Code {
	out := map[string]verdict.Code{}
	for _, res := range r.Results {
		sc := res.Assertion.Scenario
		if sc == "" {
			sc = res.Evidence.ScenarioID
		}
		if sc == "" {
			sc = res.Evidence.RunID
		}
		// last write wins if duplicates
		out[sc] = res.Overall.Code
	}
	return out
}

// DiffAvsB compares baseline A to current B.
func DiffAvsB(a, b Report) DiffResult {
	am := codesByScenario(a)
	bm := codesByScenario(b)
	d := DiffResult{
		AOverall: string(a.Overall.Code),
		BOverall: string(b.Overall.Code),
	}
	seen := map[string]bool{}
	for sc, ac := range am {
		seen[sc] = true
		bc, ok := bm[sc]
		if !ok {
			d.OnlyA = append(d.OnlyA, sc)
			continue
		}
		switch {
		case ac != verdict.Fail && bc == verdict.Fail:
			d.NewFail = append(d.NewFail, sc)
			d.Regressed = true
		case ac == verdict.Fail && bc == verdict.Pass:
			d.Fixed = append(d.Fixed, sc)
		case ac == verdict.Fail && bc == verdict.Fail:
			d.StillFail = append(d.StillFail, sc)
		case ac != verdict.Inconclusive && bc == verdict.Inconclusive:
			d.NewInc = append(d.NewInc, sc)
		case ac == verdict.Inconclusive && bc == verdict.Pass:
			d.ClearedInc = append(d.ClearedInc, sc)
		case ac == verdict.Pass && bc == verdict.Pass:
			d.Unchanged = append(d.Unchanged, sc)
		}
	}
	for sc := range bm {
		if !seen[sc] {
			d.OnlyB = append(d.OnlyB, sc)
			if bm[sc] == verdict.Fail {
				d.NewFail = append(d.NewFail, sc)
				d.Regressed = true
			}
		}
	}
	return d
}

func (d DiffResult) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Pomra report diff\n")
	fmt.Fprintf(&b, "A overall: %s\nB overall: %s\nRegressed: %v\n\n", d.AOverall, d.BOverall, d.Regressed)
	writeList := func(title string, xs []string) {
		if len(xs) == 0 {
			return
		}
		fmt.Fprintf(&b, "%s:\n", title)
		for _, x := range xs {
			fmt.Fprintf(&b, "  - %s\n", x)
		}
		fmt.Fprintln(&b)
	}
	writeList("NEW FAIL (regression)", d.NewFail)
	writeList("FIXED", d.Fixed)
	writeList("STILL FAIL", d.StillFail)
	writeList("NEW INCONCLUSIVE", d.NewInc)
	writeList("CLEARED INCONCLUSIVE", d.ClearedInc)
	writeList("ONLY IN A", d.OnlyA)
	writeList("ONLY IN B", d.OnlyB)
	return b.String()
}
