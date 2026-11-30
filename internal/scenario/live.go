package scenario

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/BTF-Kabir-2020/pomra/internal/config"
	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/stimulus"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
	"github.com/BTF-Kabir-2020/pomra/internal/witness"
)

type LiveOptions struct {
	WebhookURL    string
	WebhookSecret string
	Witness       witness.Adapter
	Body          []byte         // optional override; default built from subject
	Stimulus      stimulus.Firer // optional; default WebhookHTTP when WebhookURL set
}

// RunLive fires stimulus then observes via Witness adapter (http_json/grpc/sql/…).
// Hard stimulus/witness failures become INCONCLUSIVE Results (nil error) — never a process crash.
// Config mistakes (nil witness / missing stimulus) still return error → CLI exit 1.
func RunLive(a Assertion, opt LiveOptions) (res Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			res = InconclusiveOf(a, "engine", fmt.Sprintf("internal panic recovered: %v", r))
			err = nil
		}
	}()
	a.Normalize()
	if opt.Witness == nil {
		return Result{}, fmt.Errorf("witness adapter required")
	}
	firer := opt.Stimulus
	if firer == nil {
		if opt.WebhookURL == "" {
			return Result{}, fmt.Errorf("stimulus required: webhook url or Stimulus firer")
		}
		firer = &stimulus.WebhookHTTP{URL: opt.WebhookURL, Secret: opt.WebhookSecret}
	}
	obs := a.Observe
	if obs.PollIntervalMS == 0 {
		obs = config.Defaults()
	}

	baseline, err := opt.Witness.Snapshot(a.Subject)
	if err != nil || !baseline.ScopeOK {
		item := verdict.Item{ID: "witness", Code: verdict.Inconclusive, Message: fmt.Sprintf("baseline witness failed: %v", err)}
		ev := evidence.Bundle{Schema: evidence.Schema, RunID: uuid.NewString(), ScenarioID: a.Scenario, Subject: a.Subject, Caps: opt.Witness.Caps(), Baseline: baseline, After: baseline}
		return Result{Assertion: a, Evidence: ev, Verdicts: []verdict.Item{item}, Overall: verdict.Combine([]verdict.Item{item})}, nil
	}
	if baseline.CreditCount != a.Precondition.ExistingCreditCount {
		item := verdict.Item{ID: "precondition", Code: verdict.Inconclusive, Message: "existing_credit_count mismatch at baseline"}
		ev := evidence.Bundle{Schema: evidence.Schema, RunID: uuid.NewString(), ScenarioID: a.Scenario, Subject: a.Subject, Caps: opt.Witness.Caps(), Baseline: baseline, After: baseline}
		return Result{Assertion: a, Evidence: ev, Verdicts: []verdict.Item{item}, Overall: verdict.Combine([]verdict.Item{item})}, nil
	}

	body := opt.Body
	if len(body) == 0 {
		payload := map[string]any{
			"id":           a.Subject.EventID,
			"payment_ref":  a.Subject.PaymentRef,
			"merchant_ref": a.Subject.MerchantRef,
			"provider":     a.Subject.Provider,
			"amount":       a.Subject.ExpectedAuthoritativeAmount,
			"currency":     a.Subject.ExpectedAuthoritativeCurrency,
		}
		if a.Stimulus.TamperAmount > 0 {
			payload["amount"] = a.Stimulus.TamperAmount
		}
		if payload["id"] == "" || payload["id"] == nil {
			payload["id"] = "evt_" + a.Subject.PaymentRef
		}
		if payload["amount"] == nil || payload["amount"] == 0 {
			payload["amount"] = 10000
		}
		if payload["currency"] == nil || payload["currency"] == "" {
			payload["currency"] = "IRR"
		}
		body, _ = json.Marshal(payload)
	}

	del, fireErr := firer.Fire(body, a.Stimulus.Forged, a.Stimulus.Repeat, a.Stimulus.Workers)
	if fireErr != nil {
		item := verdict.Item{ID: "stimulus", Code: verdict.Inconclusive, Message: fmt.Sprintf("stimulus failed: %v", fireErr)}
		ev := evidence.Bundle{
			Schema: evidence.Schema, RunID: uuid.NewString(), ScenarioID: a.Scenario, Subject: a.Subject,
			Caps: opt.Witness.Caps(), Baseline: baseline, After: baseline,
			Stimulus: evidence.StimulusSummary{Forged: a.Stimulus.Forged, Workers: a.Stimulus.Workers},
		}
		return Result{Assertion: a, Evidence: ev, Verdicts: []verdict.Item{item}, Overall: verdict.Combine([]verdict.Item{item})}, nil
	}

	after := pollWitness(opt.Witness, a.Subject, obs)
	stim := evidence.StimulusSummary{
		RequestsSent:    del.Sent,
		Workers:         a.Stimulus.Workers,
		MaxInFlight:     del.MaxInFlight,
		OverlapObserved: del.Overlap,
		Forged:          a.Stimulus.Forged,
	}
	ev := evidence.Bundle{
		Schema:     evidence.Schema,
		RunID:      uuid.NewString(),
		ScenarioID: a.Scenario,
		Subject:    a.Subject,
		Caps:       opt.Witness.Caps(),
		Baseline:   baseline,
		After:      after,
		Stimulus:   stim,
		Derived:    evidence.Derive(baseline, after),
	}

	var items []verdict.Item
	if a.Scenario == "concurrent" && a.Stimulus.Workers > 1 && !stim.OverlapObserved {
		items = append(items, verdict.Item{ID: "concurrency", Code: verdict.Inconclusive, Message: "overlap not observed"})
	}
	cur := a.Subject.ExpectedAuthoritativeCurrency
	if cur == "" {
		cur = "IRR"
	}
	amt := a.Subject.ExpectedAuthoritativeAmount
	if amt == 0 {
		amt = 10000
	}
	items = append(items, verdict.EvaluateMoney(ev, verdict.Expectation{
		ExpectedDeltaCreditCount: a.Expectation.ExpectedDeltaCreditCount,
		ForbidSuccessStatus:      a.Expectation.ForbidSuccessStatus,
		RequireSuccessStatus:     a.Expectation.RequireSuccessStatus,
		RequireCompletion:        a.Expectation.RequireCompletion,
		AmountCheck:              a.Expectation.AmountCheck,
		ExpectedAmount:           amt,
		ExpectedCurrency:         cur,
	}))
	return Result{Assertion: a, Evidence: ev, Verdicts: items, Overall: verdict.Combine(items)}, nil
}

func pollWitness(w witness.Adapter, s evidence.Subject, obs config.Observe) evidence.Snapshot {
	deadline := time.Now().Add(time.Duration(obs.MaxWaitMS) * time.Millisecond)
	var last evidence.Snapshot
	same := 0
	for {
		cur, err := w.Snapshot(s)
		if err != nil {
			cur = evidence.Snapshot{ScopeOK: false, Source: w.Name()}
		}
		if last.CreditCount == cur.CreditCount && last.Complete == cur.Complete && same > 0 {
			same++
		} else {
			same = 1
		}
		last = cur
		if same >= obs.StableRequiredReads && (cur.Complete || time.Now().After(deadline)) {
			return cur
		}
		if time.Now().After(deadline) {
			return cur
		}
		time.Sleep(time.Duration(obs.PollIntervalMS) * time.Millisecond)
	}
}
