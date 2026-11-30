package verdict

import "github.com/BTF-Kabir-2020/pomra/internal/evidence"

type Code string

const (
	Pass          Code = "PASS"
	Fail          Code = "FAIL"
	Inconclusive  Code = "INCONCLUSIVE"
)

type Item struct {
	ID      string `json:"id"`
	Code    Code   `json:"code"`
	Message string `json:"message"`
}

type Overall struct {
	Code     Code   `json:"code"`
	ExitCode int    `json:"exit_code"`
	Message  string `json:"message"`
}

// Combine implements locked exit rules: FAIL wins over INCONCLUSIVE; fatal is caller's 1.
func Combine(items []Item) Overall {
	hasFail, hasInc, hasPass := false, false, false
	for _, it := range items {
		switch it.Code {
		case Fail:
			hasFail = true
		case Inconclusive:
			hasInc = true
		case Pass:
			hasPass = true
		}
	}
	switch {
	case hasFail:
		return Overall{Code: Fail, ExitCode: 2, Message: "at least one FAIL"}
	case hasInc:
		return Overall{Code: Inconclusive, ExitCode: 3, Message: "no FAIL but INCONCLUSIVE present"}
	case hasPass:
		return Overall{Code: Pass, ExitCode: 0, Message: "all PASS"}
	default:
		return Overall{Code: Inconclusive, ExitCode: 3, Message: "no verdicts"}
	}
}

type Expectation struct {
	ExpectedDeltaCreditCount int
	ForbidSuccessStatus      bool
	RequireSuccessStatus     bool
	RequireCompletion        bool
	AmountCheck              bool
	ExpectedAmount           int64
	ExpectedCurrency         string
}

// EvaluateMoney applies locked PASS/FAIL/INCONCLUSIVE rules for credit deltas.
func EvaluateMoney(ev evidence.Bundle, exp Expectation) Item {
	if !ev.Caps.CreditsByRef || !ev.Baseline.ScopeOK || !ev.After.ScopeOK {
		return Item{ID: "credits", Code: Inconclusive, Message: "credits_by_ref or scope unavailable"}
	}
	if exp.RequireCompletion && !ev.After.Complete && ev.Derived.DeltaCreditCount == 0 {
		return Item{ID: "credits", Code: Inconclusive, Message: "no completion signal and zero credit delta"}
	}
	if ev.Derived.DeltaCreditCount != exp.ExpectedDeltaCreditCount {
		return Item{
			ID:   "credits",
			Code: Fail,
			Message: "delta_credit_count mismatch",
		}
	}
	if exp.ForbidSuccessStatus && isSuccess(ev.After.PaymentStatus) {
		return Item{ID: "status", Code: Fail, Message: "forbidden success status after stimulus"}
	}
	if exp.RequireSuccessStatus && !isSuccess(ev.After.PaymentStatus) {
		if !ev.Caps.PaymentStatus {
			return Item{ID: "status", Code: Inconclusive, Message: "payment_status capability missing"}
		}
		return Item{ID: "status", Code: Fail, Message: "expected success status"}
	}
	if exp.AmountCheck {
		if !ev.Caps.CreditAmounts {
			return Item{ID: "amount", Code: Inconclusive, Message: "credit_amounts capability missing"}
		}
		base := map[string]struct{}{}
		for _, c := range ev.Baseline.Credits {
			base[c.CreditID] = struct{}{}
		}
		for _, c := range ev.After.Credits {
			if _, ok := base[c.CreditID]; ok {
				continue
			}
			if c.Amount != exp.ExpectedAmount || c.Currency != exp.ExpectedCurrency {
				return Item{ID: "amount", Code: Fail, Message: "new credit amount/currency mismatch"}
			}
		}
	}
	return Item{ID: "credits", Code: Pass, Message: "invariants held"}
}

func isSuccess(s string) bool {
	switch s {
	case "paid", "success", "credited":
		return true
	default:
		return false
	}
}
