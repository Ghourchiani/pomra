package report

import (
	"fmt"
	"strings"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
)

// Card is a one-page compliance / SecOps summary.
type Card struct {
	Title       string          `json:"title"`
	GeneratedAt string          `json:"generated_at"`
	Overall     verdict.Overall `json:"overall"`
	Score       int             `json:"score"`
	Grade       string          `json:"grade"`
	Counts      map[string]int  `json:"counts"`
	Findings    []Finding       `json:"findings"`
	Notes       []string        `json:"notes"`
}

type Finding struct {
	Scenario string `json:"scenario"`
	Code     string `json:"code"`
	Exit     int    `json:"exit_code"`
	Message  string `json:"message"`
}

// Summarize builds a compliance card from a report.
func Summarize(r Report) Card {
	pass, fail, inc := 0, 0, 0
	var findings []Finding
	for _, res := range r.Results {
		c := string(res.Overall.Code)
		switch res.Overall.Code {
		case verdict.Pass:
			pass++
		case verdict.Fail:
			fail++
		default:
			inc++
		}
		sc := res.Assertion.Scenario
		if sc == "" {
			sc = res.Evidence.ScenarioID
		}
		findings = append(findings, Finding{
			Scenario: sc,
			Code:     c,
			Exit:     res.Overall.ExitCode,
			Message:  res.Overall.Message,
		})
	}
	total := pass + fail + inc
	sc, grade := scoreGrade(pass, fail, inc, total)
	notes := []string{
		"Pomra is a local Evidence→Verdict CLI — not a payment gateway or PSP partnership product.",
		"PASS = invariants held for exercised scenarios only; missing evidence is INCONCLUSIVE (never silent PASS).",
		"FAIL = at least one security invariant broken under the named scenario — treat as regression risk.",
		"INCONCLUSIVE = could not prove (witness/network/policy) — do not claim safe.",
	}
	return Card{
		Title:       "Pomra Compliance Card",
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Overall:     r.Overall,
		Score:       sc,
		Grade:       grade,
		Counts:      map[string]int{"pass": pass, "fail": fail, "inconclusive": inc, "n": total},
		Findings:    findings,
		Notes:       notes,
	}
}

func scoreGrade(pass, fail, inc, total int) (int, string) {
	if total == 0 {
		return 0, "F"
	}
	raw := 100.0*float64(pass)/float64(total) - 15.0*float64(fail) - 5.0*float64(inc)
	if raw < 0 {
		raw = 0
	}
	if raw > 100 {
		raw = 100
	}
	s := int(raw + 0.5)
	if fail > 0 && s > 79 {
		s = 79
	}
	g := "F"
	switch {
	case s >= 97:
		g = "A+"
	case s >= 90:
		g = "A"
	case s >= 80:
		g = "B"
	case s >= 70:
		g = "C"
	case s >= 60:
		g = "D"
	}
	return s, g
}

// Text renders a plain one-pager for humans / tickets.
func (c Card) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", c.Title)
	fmt.Fprintf(&b, "Generated: %s\n", c.GeneratedAt)
	fmt.Fprintf(&b, "Overall:   %s (exit %d) — %s\n", c.Overall.Code, c.Overall.ExitCode, c.Overall.Message)
	fmt.Fprintf(&b, "Score:     %d/100 (%s)\n", c.Score, c.Grade)
	fmt.Fprintf(&b, "Counts:    n=%d  PASS=%d  FAIL=%d  INC=%d\n\n", c.Counts["n"], c.Counts["pass"], c.Counts["fail"], c.Counts["inconclusive"])
	fmt.Fprintf(&b, "Findings:\n")
	for _, f := range c.Findings {
		fmt.Fprintf(&b, "  - %-28s  %-12s  %s\n", f.Scenario, f.Code, f.Message)
	}
	fmt.Fprintf(&b, "\nNotes:\n")
	for _, n := range c.Notes {
		fmt.Fprintf(&b, "  • %s\n", n)
	}
	return b.String()
}

// Markdown renders a ticket-friendly card.
func (c Card) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", c.Title)
	fmt.Fprintf(&b, "| Field | Value |\n|-------|-------|\n")
	fmt.Fprintf(&b, "| Generated | %s |\n", c.GeneratedAt)
	fmt.Fprintf(&b, "| Overall | **%s** (exit %d) |\n", c.Overall.Code, c.Overall.ExitCode)
	fmt.Fprintf(&b, "| Score | %d/100 (%s) |\n", c.Score, c.Grade)
	fmt.Fprintf(&b, "| Counts | n=%d · PASS=%d · FAIL=%d · INC=%d |\n\n", c.Counts["n"], c.Counts["pass"], c.Counts["fail"], c.Counts["inconclusive"])
	fmt.Fprintf(&b, "## Findings\n\n| Scenario | Result | Message |\n|----------|--------|---------|\n")
	for _, f := range c.Findings {
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", f.Scenario, f.Code, f.Message)
	}
	fmt.Fprintf(&b, "\n## Notes\n\n")
	for _, n := range c.Notes {
		fmt.Fprintf(&b, "- %s\n", n)
	}
	return b.String()
}
