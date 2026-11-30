package witness

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

// GraphQLWitness is an OPTIONAL read-only witness.
// POSTs a GraphQL query; expects data.pomraState (or data.state) matching http_json shape.
type GraphQLWitness struct {
	Endpoint string
	Query    string // must return { payment_status, credits { credit_id amount currency }, processing_complete }
	Token    string // optional Bearer
	Client   *http.Client
}

func (g *GraphQLWitness) Name() string { return "graphql" }

func (g *GraphQLWitness) Caps() evidence.Capabilities {
	return evidence.Capabilities{
		CreditsByRef: true, CreditAmounts: true, PaymentStatus: true,
		Completion: true, ReadOnly: true,
	}
}

func (g *GraphQLWitness) Snapshot(s evidence.Subject) (evidence.Snapshot, error) {
	if g.Endpoint == "" || g.Query == "" {
		return evidence.Snapshot{ScopeOK: false, Source: "graphql"}, fmt.Errorf("graphql adapter optional: set endpoint+query to enable")
	}
	if err := validate.HTTPURL(g.Endpoint, validate.DefaultURLPolicy()); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "graphql"}, err
	}
	if err := validate.GraphQLQuery(g.Query); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "graphql"}, err
	}
	client := g.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second, CheckRedirect: limitRedirects}
	}
	vars := map[string]any{
		"provider":     s.Provider,
		"merchant_ref": s.MerchantRef,
		"payment_ref":  s.PaymentRef,
	}
	body, _ := json.Marshal(map[string]any{"query": g.Query, "variables": vars})
	req, err := http.NewRequest(http.MethodPost, g.Endpoint, bytes.NewReader(body))
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "graphql"}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if g.Token != "" {
		req.Header.Set("Authorization", "Bearer "+g.Token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "graphql"}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return evidence.Snapshot{ScopeOK: false, Source: "graphql"}, fmt.Errorf("graphql http %d", resp.StatusCode)
	}
	var envelope struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "graphql"}, err
	}
	if len(envelope.Errors) > 0 {
		return evidence.Snapshot{ScopeOK: false, Source: "graphql"}, fmt.Errorf("graphql errors: %s", envelope.Errors[0].Message)
	}
	raw, ok := envelope.Data["pomraState"]
	if !ok {
		raw, ok = envelope.Data["state"]
	}
	if !ok {
		return evidence.Snapshot{ScopeOK: false, Source: "graphql"}, fmt.Errorf("graphql data missing pomraState|state")
	}
	var payload struct {
		PaymentStatus string            `json:"payment_status"`
		Credits       []evidence.Credit `json:"credits"`
		Complete      bool              `json:"processing_complete"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "graphql"}, err
	}
	snap := evidence.Snapshot{
		PaymentStatus: payload.PaymentStatus,
		Credits:       payload.Credits,
		Complete:      payload.Complete,
		Source:        "graphql",
		ScopeOK:       true,
	}
	snap.Recalc()
	return snap, nil
}

var _ Adapter = (*GraphQLWitness)(nil)
