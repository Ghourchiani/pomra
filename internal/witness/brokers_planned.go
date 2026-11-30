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

// Optional observe-only adapters. Pomra never hosts these brokers.
// Kafka/Rabbit use an HTTP snapshot URL the customer exposes from their consumer
// (same JSON shape as http_json). That keeps Core free of broker dependencies.

type KafkaObserve struct {
	// SnapshotURL is a customer-owned HTTP endpoint reflecting topic-applied state.
	SnapshotURL string
	Client      *http.Client
}

func (k *KafkaObserve) Name() string { return "kafka_observe" }
func (k *KafkaObserve) Caps() evidence.Capabilities {
	return evidence.Capabilities{CreditsByRef: true, CreditAmounts: true, PaymentStatus: true, Completion: true, ReadOnly: true}
}
func (k *KafkaObserve) Snapshot(s evidence.Subject) (evidence.Snapshot, error) {
	if k.SnapshotURL == "" {
		return evidence.Snapshot{ScopeOK: false, Source: "kafka_observe"}, fmt.Errorf("kafka_observe optional: set snapshot_url (HTTP JSON from your consumer)")
	}
	return fetchWitnessJSON(k.Client, k.SnapshotURL, s, "kafka_observe")
}

type RabbitObserve struct {
	// SnapshotURL: management-backed or app-owned JSON witness endpoint.
	SnapshotURL string
	Client      *http.Client
}

func (r *RabbitObserve) Name() string { return "rabbit_observe" }
func (r *RabbitObserve) Caps() evidence.Capabilities {
	return evidence.Capabilities{CreditsByRef: true, CreditAmounts: true, PaymentStatus: true, Completion: true, ReadOnly: true}
}
func (r *RabbitObserve) Snapshot(s evidence.Subject) (evidence.Snapshot, error) {
	if r.SnapshotURL == "" {
		return evidence.Snapshot{ScopeOK: false, Source: "rabbit_observe"}, fmt.Errorf("rabbit_observe optional: set snapshot_url")
	}
	return fetchWitnessJSON(r.Client, r.SnapshotURL, s, "rabbit_observe")
}

func fetchWitnessJSON(client *http.Client, base string, s evidence.Subject, source string) (evidence.Snapshot, error) {
	if err := validate.HTTPURL(base, validate.DefaultURLPolicy()); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: source}, err
	}
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second, CheckRedirect: limitRedirects}
	}
	u, err := url.Parse(base)
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: source}, err
	}
	q := u.Query()
	q.Set("provider", s.Provider)
	q.Set("merchant_ref", s.MerchantRef)
	q.Set("payment_ref", s.PaymentRef)
	u.RawQuery = q.Encode()
	resp, err := client.Get(u.String())
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: source}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return evidence.Snapshot{ScopeOK: false, Source: source}, fmt.Errorf("%s http %d", source, resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, validate.MaxBodyBytes+1))
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: source}, err
	}
	if len(raw) > validate.MaxBodyBytes {
		return evidence.Snapshot{ScopeOK: false, Source: source}, fmt.Errorf("response too large")
	}
	var payload struct {
		PaymentStatus string            `json:"payment_status"`
		Credits       []evidence.Credit `json:"credits"`
		Complete      bool              `json:"processing_complete"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: source}, err
	}
	if err := validateWitnessPayload(payload.PaymentStatus, payload.Credits); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: source}, err
	}
	snap := evidence.Snapshot{
		PaymentStatus: payload.PaymentStatus,
		Credits:       payload.Credits,
		Complete:      payload.Complete,
		Source:        source,
		ScopeOK:       true,
	}
	snap.Recalc()
	return snap, nil
}

var (
	_ Adapter = (*KafkaObserve)(nil)
	_ Adapter = (*RabbitObserve)(nil)
)
