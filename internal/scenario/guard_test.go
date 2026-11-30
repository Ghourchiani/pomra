package scenario

import (
	"fmt"
	"testing"

	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/stimulus"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
	"github.com/BTF-Kabir-2020/pomra/internal/witness"
)

type panicWitness struct{}

func (panicWitness) Name() string { return "panic" }
func (panicWitness) Caps() evidence.Capabilities {
	return evidence.Capabilities{}
}
func (panicWitness) Snapshot(evidence.Subject) (evidence.Snapshot, error) {
	panic("witness boom")
}

type okWitness struct{}

func (okWitness) Name() string { return "ok" }
func (okWitness) Caps() evidence.Capabilities {
	return evidence.Capabilities{CreditsByRef: true}
}
func (okWitness) Snapshot(evidence.Subject) (evidence.Snapshot, error) {
	return evidence.Snapshot{ScopeOK: true, Source: "ok", CreditCount: 0, PaymentStatus: "pending"}, nil
}

type panicFirer struct{}

func (panicFirer) Fire([]byte, bool, int, int) (stimulus.DeliveryResult, error) {
	panic("fire boom")
}

type errFirer struct{}

func (errFirer) Fire([]byte, bool, int, int) (stimulus.DeliveryResult, error) {
	return stimulus.DeliveryResult{}, fmt.Errorf("network down")
}

func TestRunLiveRecoversWitnessPanic(t *testing.T) {
	sub := evidence.Subject{Provider: "generic", MerchantRef: "m1", PaymentRef: "p1", ExpectedAuthoritativeAmount: 1, ExpectedAuthoritativeCurrency: "IRR"}
	a := Forged(sub, false)
	res, err := RunLive(a, LiveOptions{Witness: panicWitness{}, Stimulus: errFirer{}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Overall.Code != verdict.Inconclusive {
		t.Fatalf("want INCONCLUSIVE got %s (%s)", res.Overall.Code, res.Overall.Message)
	}
}

func TestRunLiveRecoversFirePanic(t *testing.T) {
	sub := evidence.Subject{Provider: "generic", MerchantRef: "m1", PaymentRef: "p1", ExpectedAuthoritativeAmount: 1, ExpectedAuthoritativeCurrency: "IRR"}
	a := Forged(sub, false)
	res, err := RunLive(a, LiveOptions{Witness: okWitness{}, Stimulus: panicFirer{}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Overall.Code != verdict.Inconclusive || res.Verdicts[0].ID != "engine" {
		t.Fatalf("got %+v", res)
	}
}

func TestRunLiveStimulusErrorIsInconclusive(t *testing.T) {
	sub := evidence.Subject{Provider: "generic", MerchantRef: "m1", PaymentRef: "p1", ExpectedAuthoritativeAmount: 1, ExpectedAuthoritativeCurrency: "IRR"}
	a := Forged(sub, false)
	res, err := RunLive(a, LiveOptions{Witness: okWitness{}, Stimulus: errFirer{}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Overall.Code != verdict.Inconclusive || res.Verdicts[0].ID != "stimulus" {
		t.Fatalf("got %+v", res)
	}
}

func TestRunInstrumentedRecoversPanic(t *testing.T) {
	// nil ledger → panic inside Ensure/Snapshot path
	sub := evidence.Subject{Provider: "generic", MerchantRef: "m1", PaymentRef: "p_panic", ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR"}
	a := Forged(sub, false)
	var led *witness.Ledger
	res := RunInstrumented(a, led)
	if res.Overall.Code != verdict.Inconclusive {
		t.Fatalf("want INCONCLUSIVE on nil ledger panic, got %s %s", res.Overall.Code, res.Overall.Message)
	}
}
