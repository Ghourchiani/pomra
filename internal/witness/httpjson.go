package witness

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

// HTTPJSON is a read-only witness adapter that GETs a test endpoint.
type HTTPJSON struct {
	BaseURL    string
	Client     *http.Client
	URLPolicy  validate.URLPolicy
	SkipURLCheck bool // tests only
}

func (h *HTTPJSON) Caps() evidence.Capabilities {
	return evidence.Capabilities{
		CreditsByRef: true, CreditAmounts: true, PaymentStatus: true,
		Completion: true, ReadOnly: true,
	}
}

func (h *HTTPJSON) Snapshot(s evidence.Subject) (evidence.Snapshot, error) {
	pol := h.URLPolicy
	if pol == (validate.URLPolicy{}) {
		pol = validate.DefaultURLPolicy()
	}
	if !h.SkipURLCheck {
		if err := validate.HTTPURL(h.BaseURL, pol); err != nil {
			return evidence.Snapshot{ScopeOK: false, Source: "http_json"}, err
		}
	}
	client := h.Client
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second, CheckRedirect: limitRedirects}
	}
	u, err := url.Parse(h.BaseURL)
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "http_json"}, err
	}
	q := u.Query()
	q.Set("provider", s.Provider)
	q.Set("merchant_ref", s.MerchantRef)
	q.Set("payment_ref", s.PaymentRef)
	u.RawQuery = q.Encode()
	resp, err := client.Get(u.String())
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "http_json"}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return evidence.Snapshot{ScopeOK: false, Source: "http_json"}, fmt.Errorf("http %d", resp.StatusCode)
	}
	limited := io.LimitReader(resp.Body, validate.MaxBodyBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "http_json"}, err
	}
	if len(raw) > validate.MaxBodyBytes {
		return evidence.Snapshot{ScopeOK: false, Source: "http_json"}, fmt.Errorf("response too large")
	}
	var payload struct {
		PaymentStatus string            `json:"payment_status"`
		Credits       []evidence.Credit `json:"credits"`
		Complete      bool              `json:"processing_complete"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "http_json"}, err
	}
	if err := validateWitnessPayload(payload.PaymentStatus, payload.Credits); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "http_json"}, err
	}
	snap := evidence.Snapshot{
		PaymentStatus: payload.PaymentStatus,
		Credits:       payload.Credits,
		Complete:      payload.Complete,
		Source:        "http_json",
		ScopeOK:       true,
	}
	snap.Recalc()
	return snap, nil
}

func validateWitnessPayload(status string, credits []evidence.Credit) error {
	switch status {
	case "", "pending", "credited", "paid", "success":
	default:
		return fmt.Errorf("invalid payment_status %q", status)
	}
	if len(credits) > validate.MaxCreditsExpect {
		return fmt.Errorf("too many credits")
	}
	for _, c := range credits {
		if c.CreditID != "" {
			if err := validate.Ref("credit_id", c.CreditID); err != nil {
				return err
			}
		}
		if err := validate.Amount("credit.amount", c.Amount); err != nil {
			return err
		}
		if c.Currency != "" {
			if err := validate.Currency(c.Currency); err != nil {
				return err
			}
		}
	}
	return nil
}

func limitRedirects(_ *http.Request, via []*http.Request) error {
	if len(via) >= 3 {
		return fmt.Errorf("too many redirects")
	}
	return nil
}
