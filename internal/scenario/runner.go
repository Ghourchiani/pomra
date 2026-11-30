package scenario

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
	"github.com/BTF-Kabir-2020/pomra/internal/witness"
)

type Result struct {
	Assertion Assertion         `json:"assertion"`
	Evidence  evidence.Bundle   `json:"evidence"`
	Verdicts  []verdict.Item    `json:"verdicts"`
	Overall   verdict.Overall   `json:"overall"`
}

func RunInstrumented(a Assertion, led *witness.Ledger) (res Result) {
	defer recoverResult(a, &res)
	a.Normalize()
	if a.Expectation.RequireCompletion == false && a.Scenario != "" {
		// leave as-is
	} else if a.Scenario != "forged" || a.Expectation.ForbidSuccessStatus {
		// forged with reject still sets Done; require completion default true for money paths
	}
	// Default RequireCompletion true when not set via helpers — helpers set explicitly.

	beh := witness.BehIdempotent
	switch a.Behavior {
	case "buggy_duplicate":
		beh = witness.BehBuggyDup
	case "accept_forged":
		beh = witness.BehAcceptForge
	case "reject_forged":
		beh = witness.BehRejectForge
	case "amount_strict":
		beh = witness.BehAmountStrict
	case "amount_loose":
		beh = witness.BehAmountLoose
	case "skip_verify":
		beh = witness.BehSkipVerify
	case "require_verify":
		beh = witness.BehRequireVerify
	case "idempotent":
		beh = witness.BehIdempotent
	default:
		switch a.Scenario {
		case "forged":
			beh = witness.BehRejectForge
		case "amount_tamper":
			beh = witness.BehAmountStrict
		}
	}

	led.Ensure(a.Subject, a.Precondition.PaymentState, a.Precondition.ExistingCreditCount)
	baseline := led.Snapshot(a.Subject)

	// Precondition check
	var items []verdict.Item
	if baseline.CreditCount != a.Precondition.ExistingCreditCount {
		items = append(items, verdict.Item{ID: "precondition", Code: verdict.Inconclusive, Message: "existing_credit_count mismatch"})
		ev := led.Collect(uuid.NewString(), a.Scenario, a.Subject, baseline, baseline, evidence.StimulusSummary{})
		res = Result{Assertion: a, Evidence: ev, Verdicts: items, Overall: verdict.Combine(items)}
		return res
	}

	amount := a.Subject.ExpectedAuthoritativeAmount
	if amount == 0 {
		amount = 10000
	}
	currency := a.Subject.ExpectedAuthoritativeCurrency
	if currency == "" {
		currency = "IRR"
	}
	if a.Stimulus.TamperAmount > 0 {
		amount = a.Stimulus.TamperAmount
	}

	var inFlight int32
	var maxInFlight int32
	var overlap uint32
	var workerPanic atomic.Value // string
	total := a.Stimulus.Repeat * a.Stimulus.Workers
	var wg sync.WaitGroup
	for r := 0; r < a.Stimulus.Repeat; r++ {
		for w := 0; w < a.Stimulus.Workers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() {
					if r := recover(); r != nil {
						workerPanic.Store(fmt.Sprintf("%v", r))
					}
				}()
				cur := atomic.AddInt32(&inFlight, 1)
				for {
					old := atomic.LoadInt32(&maxInFlight)
					if cur <= old || atomic.CompareAndSwapInt32(&maxInFlight, old, cur) {
						break
					}
				}
				if cur > 1 {
					atomic.StoreUint32(&overlap, 1)
				}
				_ = led.Handle(a.Subject, a.Stimulus.Forged, amount, currency, beh)
				atomic.AddInt32(&inFlight, -1)
			}()
		}
		if a.Stimulus.Workers == 1 {
			wg.Wait()
		}
	}
	wg.Wait()

	if msg, ok := workerPanic.Load().(string); ok && msg != "" {
		res = InconclusiveOf(a, "engine", "worker panic recovered: "+msg)
		return res
	}

	stim := evidence.StimulusSummary{
		RequestsSent:    total,
		Workers:         a.Stimulus.Workers,
		MaxInFlight:     int(atomic.LoadInt32(&maxInFlight)),
		OverlapObserved: atomic.LoadUint32(&overlap) == 1,
		Forged:          a.Stimulus.Forged,
	}

	after := waitStable(led, a.Subject, a.Observe.PollIntervalMS, a.Observe.MaxWaitMS, a.Observe.StableRequiredReads)
	ev := led.Collect(uuid.NewString(), a.Scenario, a.Subject, baseline, after, stim)

	if a.Scenario == "concurrent" && a.Stimulus.Workers > 1 && !stim.OverlapObserved {
		items = append(items, verdict.Item{ID: "concurrency", Code: verdict.Inconclusive, Message: "overlap not observed"})
	}

	exp := verdict.Expectation{
		ExpectedDeltaCreditCount: a.Expectation.ExpectedDeltaCreditCount,
		ForbidSuccessStatus:      a.Expectation.ForbidSuccessStatus,
		RequireSuccessStatus:     a.Expectation.RequireSuccessStatus,
		RequireCompletion:        a.Expectation.RequireCompletion,
		AmountCheck:              a.Expectation.AmountCheck,
		ExpectedAmount:           a.Subject.ExpectedAuthoritativeAmount,
		ExpectedCurrency:         currency,
	}
	if exp.ExpectedAmount == 0 {
		exp.ExpectedAmount = 10000
	}
	items = append(items, verdict.EvaluateMoney(ev, exp))
	res = Result{Assertion: a, Evidence: ev, Verdicts: items, Overall: verdict.Combine(items)}
	return res
}

func waitStable(led *witness.Ledger, s evidence.Subject, intervalMS, maxWaitMS, need int) evidence.Snapshot {
	deadline := time.Now().Add(time.Duration(maxWaitMS) * time.Millisecond)
	var last evidence.Snapshot
	same := 0
	for {
		cur := led.Snapshot(s)
		if last.CreditCount == cur.CreditCount && last.Complete == cur.Complete && same > 0 {
			same++
		} else {
			same = 1
		}
		last = cur
		if same >= need && (cur.Complete || time.Now().After(deadline)) {
			return cur
		}
		if time.Now().After(deadline) {
			return cur
		}
		time.Sleep(time.Duration(intervalMS) * time.Millisecond)
	}
}

// Helpers for built-in scenarios
func Forged(sub evidence.Subject, accept bool) Assertion {
	beh := "reject_forged"
	delta := 0
	forbid := true
	if accept {
		beh = "accept_forged"
	}
	return Assertion{
		Schema: AssertionSchema, Scenario: "forged", Subject: sub,
		Precondition: Precondition{PaymentState: "pending", ExistingCreditCount: 0},
		Expectation:  Expectation{ExpectedDeltaCreditCount: delta, ForbidSuccessStatus: forbid, RequireCompletion: true},
		Stimulus:     Stimulus{Repeat: 1, Workers: 1, Forged: true},
		Behavior:     beh,
	}
}

func ReplayAfterSuccess(sub evidence.Subject) Assertion {
	return Assertion{
		Schema: AssertionSchema, Scenario: "replay_after_success", Subject: sub,
		Precondition: Precondition{PaymentState: "credited", ExistingCreditCount: 1},
		Expectation:  Expectation{ExpectedDeltaCreditCount: 0, RequireCompletion: true},
		Stimulus:     Stimulus{Repeat: 3, Workers: 1, Forged: false},
		Behavior:     "idempotent",
	}
}

func DuplicateInitial(sub evidence.Subject, buggy bool) Assertion {
	beh := "idempotent"
	if buggy {
		beh = "buggy_duplicate"
	}
	return Assertion{
		Schema: AssertionSchema, Scenario: "duplicate_initial", Subject: sub,
		Precondition: Precondition{PaymentState: "pending", ExistingCreditCount: 0},
		Expectation:  Expectation{ExpectedDeltaCreditCount: 1, RequireSuccessStatus: true, RequireCompletion: true},
		Stimulus:     Stimulus{Repeat: 5, Workers: 1, Forged: false},
		Behavior:     beh,
	}
}

func Concurrent(sub evidence.Subject, buggy bool) Assertion {
	beh := "idempotent"
	if buggy {
		beh = "buggy_duplicate"
	}
	return Assertion{
		Schema: AssertionSchema, Scenario: "concurrent", Subject: sub,
		Precondition: Precondition{PaymentState: "pending", ExistingCreditCount: 0},
		Expectation:  Expectation{ExpectedDeltaCreditCount: 1, RequireSuccessStatus: true, RequireCompletion: true},
		Stimulus:     Stimulus{Repeat: 2, Workers: 20, Forged: false},
		Behavior:     beh,
	}
}

func AmountTamper(sub evidence.Subject, loose bool) Assertion {
	beh := "amount_strict"
	delta := 0
	if loose {
		beh = "amount_loose"
		delta = 1 // will FAIL amount check
	}
	sub.ExpectedAuthoritativeAmount = 10000
	sub.ExpectedAuthoritativeCurrency = "IRR"
	return Assertion{
		Schema: AssertionSchema, Scenario: "amount_tamper", Subject: sub,
		Precondition: Precondition{PaymentState: "pending", ExistingCreditCount: 0},
		Expectation: Expectation{
			ExpectedDeltaCreditCount: delta, RequireCompletion: true, AmountCheck: true,
			ForbidSuccessStatus: !loose,
		},
		Stimulus: Stimulus{Repeat: 1, Workers: 1, Forged: false, TamperAmount: 999999},
		Behavior: beh,
	}
}
