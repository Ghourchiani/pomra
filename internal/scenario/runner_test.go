package scenario

import (
	"testing"

	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
	"github.com/BTF-Kabir-2020/pomra/internal/witness"
)

func sub(ref string) evidence.Subject {
	return evidence.Subject{Provider: "generic", MerchantRef: "m", PaymentRef: ref, ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR"}
}

func TestForgedRejectPASS(t *testing.T) {
	led := witness.NewLedger()
	r := RunInstrumented(Forged(sub("p1"), false), led)
	if r.Overall.Code != verdict.Pass {
		t.Fatalf("want PASS got %+v %v", r.Overall, r.Verdicts)
	}
}

func TestForgedAcceptFAIL(t *testing.T) {
	led := witness.NewLedger()
	r := RunInstrumented(Forged(sub("p2"), true), led)
	if r.Overall.Code != verdict.Fail {
		t.Fatalf("want FAIL got %+v %v", r.Overall, r.Verdicts)
	}
}

func TestReplayPASS(t *testing.T) {
	led := witness.NewLedger()
	r := RunInstrumented(ReplayAfterSuccess(sub("p3")), led)
	if r.Overall.Code != verdict.Pass {
		t.Fatalf("want PASS got %+v %v", r.Overall, r.Verdicts)
	}
}

func TestDuplicateIdempotentPASS(t *testing.T) {
	led := witness.NewLedger()
	r := RunInstrumented(DuplicateInitial(sub("p4"), false), led)
	if r.Overall.Code != verdict.Pass {
		t.Fatalf("want PASS got %+v %v", r.Overall, r.Verdicts)
	}
}

func TestDuplicateBuggyFAIL(t *testing.T) {
	led := witness.NewLedger()
	r := RunInstrumented(DuplicateInitial(sub("p5"), true), led)
	if r.Overall.Code != verdict.Fail {
		t.Fatalf("want FAIL got %+v %v", r.Overall, r.Verdicts)
	}
}

func TestConcurrentIdempotentPASS(t *testing.T) {
	led := witness.NewLedger()
	r := RunInstrumented(Concurrent(sub("p6"), false), led)
	if r.Overall.Code != verdict.Pass && r.Overall.Code != verdict.Inconclusive {
		t.Fatalf("want PASS or INCONCLUSIVE(overlap) got %+v %v stim=%+v", r.Overall, r.Verdicts, r.Evidence.Stimulus)
	}
	if r.Overall.Code == verdict.Pass && r.Evidence.Derived.DeltaCreditCount != 1 {
		t.Fatalf("delta=%d", r.Evidence.Derived.DeltaCreditCount)
	}
}

func TestConcurrentBuggyFAIL(t *testing.T) {
	led := witness.NewLedger()
	r := RunInstrumented(Concurrent(sub("p7"), true), led)
	if r.Overall.Code != verdict.Fail && r.Overall.Code != verdict.Inconclusive {
		t.Fatalf("want FAIL/INCONCLUSIVE got %+v", r.Overall)
	}
}

func TestAmountStrictPASS(t *testing.T) {
	led := witness.NewLedger()
	r := RunInstrumented(AmountTamper(sub("p8"), false), led)
	if r.Overall.Code != verdict.Pass {
		t.Fatalf("want PASS got %+v %v", r.Overall, r.Verdicts)
	}
}

func TestAmountLooseFAIL(t *testing.T) {
	led := witness.NewLedger()
	r := RunInstrumented(AmountTamper(sub("p9"), true), led)
	if r.Overall.Code != verdict.Fail {
		t.Fatalf("want FAIL got %+v %v", r.Overall, r.Verdicts)
	}
}
