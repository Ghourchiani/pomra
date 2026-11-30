package scenario

import (
	"github.com/google/uuid"
	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
	"github.com/BTF-Kabir-2020/pomra/internal/witness"
)

// VerifyAPISkipVerify: buggy handler credits on callback alone → expect FAIL (delta should be 0).
func VerifyAPISkipVerify(sub evidence.Subject) Assertion {
	return Assertion{
		Schema: AssertionSchema, Scenario: "verify_api_skip", Subject: sub,
		Precondition: Precondition{PaymentState: "pending", ExistingCreditCount: 0},
		Expectation:  Expectation{ExpectedDeltaCreditCount: 0, ForbidSuccessStatus: true, RequireCompletion: true},
		Stimulus:     Stimulus{Repeat: 1, Workers: 1, Forged: false},
		Behavior:     "skip_verify",
	}
}

// VerifyAPIRequireVerify: secure handler — callback then verify → exactly one credit.
func VerifyAPIRequireVerify(sub evidence.Subject) Assertion {
	return Assertion{
		Schema: AssertionSchema, Scenario: "verify_api_ok", Subject: sub,
		Precondition: Precondition{PaymentState: "pending", ExistingCreditCount: 0},
		Expectation:  Expectation{ExpectedDeltaCreditCount: 1, RequireSuccessStatus: true, RequireCompletion: true},
		Stimulus:     Stimulus{Repeat: 1, Workers: 1, Forged: false},
		Behavior:     "require_verify",
	}
}

// RunVerifyAPIInstrumented runs callback (+ optional verify) for Iran-style flows.
func RunVerifyAPIInstrumented(a Assertion, led *witness.Ledger, doVerify bool, verifyOK bool) (res Result) {
	defer recoverResult(a, &res)
	a.Normalize()
	beh := witness.BehRequireVerify
	if a.Behavior == "skip_verify" {
		beh = witness.BehSkipVerify
	}
	led.Ensure(a.Subject, a.Precondition.PaymentState, a.Precondition.ExistingCreditCount)
	baseline := led.Snapshot(a.Subject)
	amount := a.Subject.ExpectedAuthoritativeAmount
	if amount == 0 {
		amount = 10000
	}
	cur := a.Subject.ExpectedAuthoritativeCurrency
	if cur == "" {
		cur = "IRR"
	}
	_ = led.Handle(a.Subject, false, amount, cur, beh)
	if doVerify && beh == witness.BehRequireVerify {
		_ = led.Verify(a.Subject, amount, cur, verifyOK)
	}
	after := led.Snapshot(a.Subject)
	stim := evidence.StimulusSummary{RequestsSent: 1, Workers: 1, MaxInFlight: 1, OverlapObserved: false}
	ev := led.Collect(uuid.NewString(), a.Scenario, a.Subject, baseline, after, stim)
	items := []verdict.Item{verdict.EvaluateMoney(ev, verdict.Expectation{
		ExpectedDeltaCreditCount: a.Expectation.ExpectedDeltaCreditCount,
		ForbidSuccessStatus:      a.Expectation.ForbidSuccessStatus,
		RequireSuccessStatus:     a.Expectation.RequireSuccessStatus,
		RequireCompletion:        a.Expectation.RequireCompletion,
		ExpectedAmount:           amount,
		ExpectedCurrency:         cur,
	})}
	res = Result{Assertion: a, Evidence: ev, Verdicts: items, Overall: verdict.Combine(items)}
	return res
}
