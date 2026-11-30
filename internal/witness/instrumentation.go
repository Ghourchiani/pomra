package witness

import (
	"fmt"
	"sync"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/google/uuid"
)

// Ledger is an in-process instrumentation adapter (test/demo).
type Ledger struct {
	mu sync.Mutex
	// key: provider|merchant|payment
	payments map[string]*paymentRec
}

type paymentRec struct {
	Status  string
	Credits []evidence.Credit
	Done    bool
}

func NewLedger() *Ledger {
	return &Ledger{payments: map[string]*paymentRec{}}
}

func key(s evidence.Subject) string {
	return s.Provider + "|" + s.MerchantRef + "|" + s.PaymentRef
}

func (l *Ledger) Caps() evidence.Capabilities {
	return evidence.Capabilities{
		CreditsByRef: true, CreditAmounts: true, PaymentStatus: true,
		Completion: true, ReadOnly: false,
	}
}

func (l *Ledger) Ensure(s evidence.Subject, state string, credits int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	k := key(s)
	p := &paymentRec{Status: state, Credits: nil, Done: state == "credited"}
	for i := 0; i < credits; i++ {
		p.Credits = append(p.Credits, evidence.Credit{
			CreditID:  "c_pre_" + uuid.NewString()[:8],
			Amount:    s.ExpectedAuthoritativeAmount,
			Currency:  defaultCur(s),
			CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
			Source:    "precondition",
		})
	}
	if s.ExpectedAuthoritativeAmount == 0 && credits > 0 {
		for i := range p.Credits {
			p.Credits[i].Amount = 10000
		}
	}
	l.payments[k] = p
}

func defaultCur(s evidence.Subject) string {
	if s.ExpectedAuthoritativeCurrency != "" {
		return s.ExpectedAuthoritativeCurrency
	}
	return "IRR"
}

// ApplyCallback models handler behavior variants for demos/tests.
type Behavior string

const (
	BehIdempotent   Behavior = "idempotent"
	BehBuggyDup     Behavior = "buggy_duplicate"
	BehAcceptForge  Behavior = "accept_forged"
	BehRejectForge  Behavior = "reject_forged"
	BehAmountStrict Behavior = "amount_strict"
	BehAmountLoose  Behavior = "amount_loose"
	// Iran verify_api: callback alone must NOT credit; Verify() credits.
	BehSkipVerify    Behavior = "skip_verify"    // buggy: credit on callback
	BehRequireVerify Behavior = "require_verify" // secure: wait for Verify()
)

func (l *Ledger) Handle(s evidence.Subject, forged bool, amount int64, currency string, beh Behavior) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	k := key(s)
	p := l.payments[k]
	if p == nil {
		p = &paymentRec{Status: "pending"}
		l.payments[k] = p
	}
	if forged {
		switch beh {
		case BehAcceptForge:
			// insecure: treat as success
		case BehRejectForge, BehIdempotent, BehBuggyDup, BehAmountStrict, BehAmountLoose, BehRequireVerify, BehSkipVerify:
			p.Done = true
			return fmt.Errorf("rejected forged")
		}
	}
	if beh == BehRequireVerify {
		// Secure Iran-style: record callback seen, do not credit yet.
		p.Done = true
		return nil
	}
	if beh == BehSkipVerify {
		// Buggy: trust callback Status=OK without verify API.
		p.Credits = append(p.Credits, evidence.Credit{
			CreditID:  "c_" + uuid.NewString()[:8],
			Amount:    amount,
			Currency:  currency,
			CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
			Source:    "callback_unverified",
		})
		p.Status = "credited"
		p.Done = true
		return nil
	}
	authAmt := s.ExpectedAuthoritativeAmount
	if authAmt == 0 {
		authAmt = 10000
	}
	authCur := defaultCur(s)
	if amount == 0 {
		amount = authAmt
	}
	if currency == "" {
		currency = authCur
	}

	switch beh {
	case BehAmountStrict:
		if amount != authAmt || currency != authCur {
			p.Done = true
			return fmt.Errorf("amount rejected")
		}
	case BehAmountLoose:
		// insecure: credit tampered amount
		authAmt = amount
		authCur = currency
	}

	switch beh {
	case BehBuggyDup, BehAcceptForge, BehAmountLoose:
		c := evidence.Credit{
			CreditID:  "c_" + uuid.NewString()[:8],
			Amount:    authAmt,
			Currency:  authCur,
			CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
			Source:    "callback",
		}
		p.Credits = append(p.Credits, c)
		p.Status = "credited"
		p.Done = true
	case BehIdempotent, BehAmountStrict, BehRejectForge:
		if len(p.Credits) == 0 {
			p.Credits = append(p.Credits, evidence.Credit{
				CreditID:  "c_" + uuid.NewString()[:8],
				Amount:    authAmt,
				Currency:  authCur,
				CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
				Source:    "callback",
			})
		}
		p.Status = "credited"
		p.Done = true
	}
	return nil
}

// Verify models post-callback confirm-before-trust (Zarinpal/IDPay-style).
func (l *Ledger) Verify(s evidence.Subject, amount int64, currency string, ok bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	k := key(s)
	p := l.payments[k]
	if p == nil {
		p = &paymentRec{Status: "pending"}
		l.payments[k] = p
	}
	p.Done = true
	if !ok {
		return fmt.Errorf("verify rejected")
	}
	authAmt := s.ExpectedAuthoritativeAmount
	if authAmt == 0 {
		authAmt = 10000
	}
	if amount != 0 && amount != authAmt {
		return fmt.Errorf("verify amount mismatch")
	}
	if currency == "" {
		currency = defaultCur(s)
	}
	if len(p.Credits) == 0 {
		p.Credits = append(p.Credits, evidence.Credit{
			CreditID:  "c_" + uuid.NewString()[:8],
			Amount:    authAmt,
			Currency:  currency,
			CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
			Source:    "verify_api",
		})
	}
	p.Status = "credited"
	return nil
}

func (l *Ledger) Snapshot(s evidence.Subject) evidence.Snapshot {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := l.payments[key(s)]
	snap := evidence.Snapshot{Source: "instrumentation", ScopeOK: true}
	if p == nil {
		snap.PaymentStatus = "pending"
		snap.Credits = nil
		snap.Recalc()
		return snap
	}
	// copy
	credits := append([]evidence.Credit{}, p.Credits...)
	snap.Credits = credits
	snap.PaymentStatus = p.Status
	snap.Complete = p.Done
	snap.Recalc()
	return snap
}

func (l *Ledger) Collect(runID, scenario string, s evidence.Subject, baseline, after evidence.Snapshot, stim evidence.StimulusSummary) evidence.Bundle {
	b := evidence.Bundle{
		Schema:     evidence.Schema,
		RunID:      runID,
		ScenarioID: scenario,
		Collected:  time.Now().UTC(),
		Subject:    s,
		Caps:       l.Caps(),
		Baseline:   baseline,
		After:      after,
		Stimulus:   stim,
	}
	b.Derived = evidence.Derive(baseline, after)
	return b
}
