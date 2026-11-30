package scenario_test

import (
	"testing"

	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/scenario"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
	"github.com/BTF-Kabir-2020/pomra/internal/witness"
)

func TestVerifyAPIBuggySkipFails(t *testing.T) {
	led := witness.NewLedger()
	sub := evidence.Subject{Provider: "zarinpal", MerchantRef: "m", PaymentRef: "pay_zp1", ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR"}
	a := scenario.VerifyAPISkipVerify(sub)
	// expectation delta 0 but skip_verify credits → FAIL
	r := scenario.RunVerifyAPIInstrumented(a, led, false, false)
	if r.Overall.Code != verdict.Fail {
		t.Fatalf("want FAIL got %s %s", r.Overall.Code, r.Overall.Message)
	}
}

func TestVerifyAPISecureOK(t *testing.T) {
	led := witness.NewLedger()
	sub := evidence.Subject{Provider: "zarinpal", MerchantRef: "m", PaymentRef: "pay_zp2", ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR"}
	a := scenario.VerifyAPIRequireVerify(sub)
	r := scenario.RunVerifyAPIInstrumented(a, led, true, true)
	if r.Overall.Code != verdict.Pass {
		t.Fatalf("want PASS got %s %s", r.Overall.Code, r.Overall.Message)
	}
}

func TestVerifyAPISecureWithoutVerifyNoCredit(t *testing.T) {
	led := witness.NewLedger()
	sub := evidence.Subject{Provider: "idpay", MerchantRef: "m", PaymentRef: "pay_id1", ExpectedAuthoritativeAmount: 5000, ExpectedAuthoritativeCurrency: "IRR"}
	a := scenario.VerifyAPIRequireVerify(sub)
	a.Expectation.ExpectedDeltaCreditCount = 0
	a.Expectation.RequireSuccessStatus = false
	a.Expectation.ForbidSuccessStatus = true
	r := scenario.RunVerifyAPIInstrumented(a, led, false, false)
	if r.Overall.Code != verdict.Pass {
		t.Fatalf("want PASS (no credit yet) got %s %s", r.Overall.Code, r.Overall.Message)
	}
}
