package score

import (
	"fmt"
	"strings"

	"github.com/BTF-Kabir-2020/pomra/internal/report"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
)

// Score is the shareable "Payment Truth Score" (0–100).
// Viral hook: one number + grade for README badges / LinkedIn screenshots.

type Result struct {
	Score   int    `json:"score"`
	Grade   string `json:"grade"` // A+ .. F
	Passed  int    `json:"passed"`
	Failed  int    `json:"failed"`
	Inconc  int    `json:"inconclusive"`
	Total   int    `json:"total"`
	Headline string `json:"headline"`
	Share   string `json:"share_line"`
}

func FromReport(r report.Report) Result {
	var pass, fail, inc int
	for _, res := range r.Results {
		switch res.Overall.Code {
		case verdict.Pass:
			pass++
		case verdict.Fail:
			fail++
		default:
			inc++
		}
	}
	total := pass + fail + inc
	if total == 0 {
		return Result{Score: 0, Grade: "F", Headline: "No scenarios run", Share: "Pomra: no score yet"}
	}
	// FAIL hurts hardest; INCONCLUSIVE soft penalty (missing evidence ≠ safe).
	raw := 100.0*float64(pass)/float64(total) - 15.0*float64(fail) - 5.0*float64(inc)
	if raw < 0 {
		raw = 0
	}
	if raw > 100 {
		raw = 100
	}
	s := int(raw + 0.5)
	// If any FAIL, cap below 80 — cannot claim A with a known double-credit.
	if fail > 0 && s > 79 {
		s = 79
	}
	out := Result{
		Score: s, Grade: grade(s), Passed: pass, Failed: fail, Inconc: inc, Total: total,
	}
	out.Headline = headline(out)
	out.Share = fmt.Sprintf("Pomra Score %d/100 (%s) — %d PASS · %d FAIL · %d INCONCLUSIVE", s, out.Grade, pass, fail, inc)
	return out
}

func grade(s int) string {
	switch {
	case s >= 97:
		return "A+"
	case s >= 90:
		return "A"
	case s >= 80:
		return "B"
	case s >= 70:
		return "C"
	case s >= 60:
		return "D"
	default:
		return "F"
	}
}

func headline(r Result) string {
	if r.Failed > 0 {
		return "Unsafe under controlled payment scenarios — fix before you ship."
	}
	if r.Inconc > 0 {
		return "No FAIL, but evidence gaps remain — do not treat as proven safe."
	}
	return "Scenarios held. Keep this green in CI."
}

// Board is a terminal scoreboard (ANSI optional).
func Board(r Result, color bool) string {
	bar := progressBar(r.Score, 20)
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString("╔══════════════════════════════════════════════╗\n")
	b.WriteString("║           POMRA SCOREBOARD                ║\n")
	b.WriteString("╠══════════════════════════════════════════════╣\n")
	fmt.Fprintf(&b, "║  Score  %-4d / 100     Grade  %-4s           ║\n", r.Score, r.Grade)
	fmt.Fprintf(&b, "║  [%s]                  ║\n", bar)
	fmt.Fprintf(&b, "║  PASS %-3d  FAIL %-3d  INC %-3d  n=%-3d        ║\n", r.Passed, r.Failed, r.Inconc, r.Total)
	b.WriteString("╚══════════════════════════════════════════════╝\n")
	b.WriteString(r.Headline)
	b.WriteString("\n")
	b.WriteString(r.Share)
	b.WriteString("\n")
	if color && r.Failed > 0 {
		return "\033[31m" + b.String() + "\033[0m"
	}
	if color && r.Failed == 0 && r.Inconc == 0 {
		return "\033[32m" + b.String() + "\033[0m"
	}
	return b.String()
}

func progressBar(score, width int) string {
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	filled := score * width / 100
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}
