package scenario

import (
	"github.com/BTF-Kabir-2020/pomra/internal/config"
	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
)

const AssertionSchema = "pomra.assertion.v0.1"

type Assertion struct {
	Schema       string             `json:"schema"`
	Scenario     string             `json:"scenario"`
	Subject      evidence.Subject   `json:"subject"`
	Precondition Precondition       `json:"precondition"`
	Expectation  Expectation        `json:"expectation"`
	Stimulus     Stimulus           `json:"stimulus"`
	Observe      config.Observe     `json:"observe"`
	Behavior     string             `json:"behavior,omitempty"` // test harness only
}

type Precondition struct {
	PaymentState        string `json:"payment_state"`
	ExistingCreditCount int    `json:"existing_credit_count"`
}

type Expectation struct {
	ExpectedDeltaCreditCount int  `json:"expected_delta_credit_count"`
	ForbidSuccessStatus      bool `json:"forbid_success_status"`
	RequireSuccessStatus     bool `json:"require_success_status"`
	RequireCompletion        bool `json:"require_completion"`
	AmountCheck              bool `json:"amount_check"`
}

type Stimulus struct {
	Repeat       int   `json:"repeat"`
	Workers      int   `json:"workers"`
	Forged       bool  `json:"forged"`
	TamperAmount int64 `json:"tamper_amount"`
}

func (a *Assertion) Normalize() {
	if a.Schema == "" {
		a.Schema = AssertionSchema
	}
	if a.Stimulus.Repeat < 1 {
		a.Stimulus.Repeat = 1
	}
	if a.Stimulus.Workers < 1 {
		a.Stimulus.Workers = 1
	}
	d := config.Defaults()
	if a.Observe.PollIntervalMS == 0 {
		a.Observe.PollIntervalMS = d.PollIntervalMS
	}
	if a.Observe.MaxWaitMS == 0 {
		a.Observe.MaxWaitMS = d.MaxWaitMS
	}
	if a.Observe.StableRequiredReads == 0 {
		a.Observe.StableRequiredReads = d.StableRequiredReads
	}
	// default require_completion true unless explicitly false in JSON — use pointer in future;
	// for v0.1: if scenario needs completion semantics, Expectation.RequireCompletion set by helpers.
}
