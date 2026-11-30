package evidence

import "time"

const Schema = "pomra.evidence.v0.1"

type Subject struct {
	Provider                      string `json:"provider"`
	MerchantRef                   string `json:"merchant_ref"`
	PaymentRef                    string `json:"payment_ref"`
	AccountRef                    string `json:"account_ref,omitempty"`
	EventID                       string `json:"event_id,omitempty"`
	ExpectedAuthoritativeAmount   int64  `json:"expected_authoritative_amount,omitempty"`
	ExpectedAuthoritativeCurrency string `json:"expected_authoritative_currency,omitempty"`
}

type Capabilities struct {
	CreditsByRef  bool `json:"credits_by_ref"`
	CreditAmounts bool `json:"credit_amounts"`
	PaymentStatus bool `json:"payment_status"`
	Balance       bool `json:"balance"`
	SideEffects   bool `json:"side_effects"`
	Completion    bool `json:"completion"`
	ReadOnly      bool `json:"read_only"`
}

type Credit struct {
	CreditID  string `json:"credit_id"`
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
	CreatedAt string `json:"created_at,omitempty"`
	Source    string `json:"source,omitempty"`
}

type Snapshot struct {
	PaymentStatus string   `json:"payment_status,omitempty"`
	Credits       []Credit `json:"credits"`
	CreditCount   int      `json:"credit_count"`
	AmountSum     int64    `json:"credit_amount_sum,omitempty"`
	Complete      bool     `json:"processing_complete,omitempty"`
	Source        string   `json:"source"`
	ScopeOK       bool     `json:"scope_ok"`
}

type StimulusSummary struct {
	RequestsSent   int  `json:"requests_sent"`
	Workers        int  `json:"workers"`
	MaxInFlight    int  `json:"max_in_flight"`
	OverlapObserved bool `json:"overlap_observed"`
	Forged         bool `json:"forged,omitempty"`
}

type Derived struct {
	DeltaCreditCount int      `json:"delta_credit_count"`
	DeltaAmountSum   int64    `json:"delta_amount_sum"`
	NewCreditIDs     []string `json:"new_credit_ids"`
}

type Bundle struct {
	Schema     string          `json:"schema"`
	RunID      string          `json:"run_id"`
	ScenarioID string          `json:"scenario_id"`
	Collected  time.Time       `json:"collected_at"`
	Subject    Subject         `json:"subject"`
	Caps       Capabilities    `json:"capabilities"`
	Baseline   Snapshot        `json:"baseline"`
	After      Snapshot        `json:"after"`
	Stimulus   StimulusSummary `json:"stimulus"`
	Derived    Derived         `json:"derived"`
	Notes      []string        `json:"notes,omitempty"`
}

func Derive(baseline, after Snapshot) Derived {
	baseIDs := map[string]struct{}{}
	for _, c := range baseline.Credits {
		baseIDs[c.CreditID] = struct{}{}
	}
	var newIDs []string
	var sumNew int64
	for _, c := range after.Credits {
		if _, ok := baseIDs[c.CreditID]; !ok {
			newIDs = append(newIDs, c.CreditID)
			sumNew += c.Amount
		}
	}
	return Derived{
		DeltaCreditCount: after.CreditCount - baseline.CreditCount,
		DeltaAmountSum:   after.AmountSum - baseline.AmountSum,
		NewCreditIDs:     newIDs,
	}
}

func (s *Snapshot) Recalc() {
	s.CreditCount = len(s.Credits)
	var sum int64
	for _, c := range s.Credits {
		sum += c.Amount
	}
	s.AmountSum = sum
}
