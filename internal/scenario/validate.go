package scenario

import (
	"fmt"

	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

// Validate applies structural + security checks (fail closed).
func (a Assertion) Validate() error {
	if a.Schema != "" && a.Schema != AssertionSchema {
		return fmt.Errorf("validate: unsupported schema %q", a.Schema)
	}
	if err := validate.Scenario(a.Scenario); err != nil {
		return err
	}
	if err := validate.ProviderID(a.Subject.Provider); err != nil {
		return err
	}
	if err := validate.Ref("merchant_ref", a.Subject.MerchantRef); err != nil {
		return err
	}
	if err := validate.Ref("payment_ref", a.Subject.PaymentRef); err != nil {
		return err
	}
	if a.Subject.AccountRef != "" {
		if err := validate.Ref("account_ref", a.Subject.AccountRef); err != nil {
			return err
		}
	}
	if a.Subject.EventID != "" {
		if err := validate.Ref("event_id", a.Subject.EventID); err != nil {
			return err
		}
	}
	if err := validate.Currency(a.Subject.ExpectedAuthoritativeCurrency); err != nil {
		return err
	}
	if err := validate.Amount("expected_authoritative_amount", a.Subject.ExpectedAuthoritativeAmount); err != nil {
		return err
	}
	if err := validate.PaymentState(a.Precondition.PaymentState); err != nil {
		return err
	}
	if a.Precondition.ExistingCreditCount < 0 || a.Precondition.ExistingCreditCount > validate.MaxCreditsExpect {
		return fmt.Errorf("validate: existing_credit_count out of range")
	}
	if a.Expectation.ExpectedDeltaCreditCount < 0 || a.Expectation.ExpectedDeltaCreditCount > validate.MaxCreditsExpect {
		return fmt.Errorf("validate: expected_delta_credit_count out of range")
	}
	if a.Expectation.ForbidSuccessStatus && a.Expectation.RequireSuccessStatus {
		return fmt.Errorf("validate: forbid_success_status and require_success_status are mutually exclusive")
	}
	if err := validate.Stimulus(a.Stimulus.Repeat, a.Stimulus.Workers); err != nil {
		return err
	}
	if err := validate.Amount("tamper_amount", a.Stimulus.TamperAmount); err != nil {
		return err
	}
	if a.Observe.PollIntervalMS != 0 || a.Observe.MaxWaitMS != 0 || a.Observe.StableRequiredReads != 0 {
		poll, maxW, st := a.Observe.PollIntervalMS, a.Observe.MaxWaitMS, a.Observe.StableRequiredReads
		if poll == 0 {
			poll = 50
		}
		if maxW == 0 {
			maxW = 2000
		}
		if st == 0 {
			st = 2
		}
		if err := validate.Observe(poll, maxW, st); err != nil {
			return err
		}
	}
	return nil
}
