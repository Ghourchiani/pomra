package scenario_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/provider"
	"github.com/BTF-Kabir-2020/pomra/internal/scenario"
	"github.com/BTF-Kabir-2020/pomra/internal/verdict"
	"github.com/BTF-Kabir-2020/pomra/internal/witness"
)

// mockSUT is a tiny payment webhook + witness endpoint for live e2e.
type mockSUT struct {
	mu      sync.Mutex
	secret  string
	credits map[string][]evidence.Credit // payment_ref -> credits
	status  map[string]string
	buggy   bool // if true, duplicate deliveries create extra credits
}

func newMockSUT(secret string, buggy bool) *mockSUT {
	return &mockSUT{
		secret:  secret,
		credits: map[string][]evidence.Credit{},
		status:  map[string]string{},
		buggy:   buggy,
	}
}

func (m *mockSUT) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/webhook", m.handleWebhook)
	mux.HandleFunc("/state", m.handleState)
	return mux
}

func (m *mockSUT) handleWebhook(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	ts, _ := strconv.ParseInt(r.Header.Get("X-Timestamp"), 10, 64)
	sig := r.Header.Get("X-Signature")
	ok, _ := provider.VerifyGeneric(m.secret, string(body), sig, ts, provider.NowUnix(), 300)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	var payload struct {
		PaymentRef  string `json:"payment_ref"`
		MerchantRef string `json:"merchant_ref"`
		Amount      int64  `json:"amount"`
		Currency    string `json:"currency"`
	}
	_ = json.Unmarshal(body, &payload)
	if payload.PaymentRef == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	cur := m.credits[payload.PaymentRef]
	if len(cur) == 0 || m.buggy {
		id := "c_" + payload.PaymentRef + "_" + strconv.Itoa(len(cur)+1)
		m.credits[payload.PaymentRef] = append(cur, evidence.Credit{
			CreditID: id, Amount: payload.Amount, Currency: payload.Currency,
		})
		m.status[payload.PaymentRef] = "credited"
	}
	w.WriteHeader(http.StatusOK)
}

func (m *mockSUT) handleState(w http.ResponseWriter, r *http.Request) {
	ref := r.URL.Query().Get("payment_ref")
	m.mu.Lock()
	defer m.mu.Unlock()
	credits := m.credits[ref]
	if credits == nil {
		credits = []evidence.Credit{}
	}
	st := m.status[ref]
	if st == "" {
		st = "pending"
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"payment_status":       st,
		"credits":              credits,
		"processing_complete":  true,
	})
}

func TestLoadAssertionFile(t *testing.T) {
	a, err := scenario.LoadAssertionFile("../../examples/scenarios/forged.example.json")
	if err != nil {
		t.Fatal(err)
	}
	if a.Scenario != "forged" || a.Stimulus.Forged != true {
		t.Fatalf("unexpected assertion: %+v", a)
	}
}

func TestLiveForgedRejected(t *testing.T) {
	sut := newMockSUT("test-secret", false)
	srv := httptest.NewServer(sut.Handler())
	defer srv.Close()

	sub := evidence.Subject{
		Provider: "generic", MerchantRef: "m1", PaymentRef: "pay_forge",
		ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR",
	}
	a := scenario.Forged(sub, false)
	a.Observe.PollIntervalMS = 20
	a.Observe.MaxWaitMS = 500
	a.Observe.StableRequiredReads = 2

	adap := witness.HTTPJSONBridge{Inner: &witness.HTTPJSON{BaseURL: srv.URL + "/state"}}
	res, err := scenario.RunLive(a, scenario.LiveOptions{
		WebhookURL: srv.URL + "/webhook", WebhookSecret: "test-secret", Witness: adap,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Overall.Code != verdict.Pass {
		t.Fatalf("want PASS got %s: %s", res.Overall.Code, res.Overall.Message)
	}
}

func TestLiveDuplicateIdempotent(t *testing.T) {
	sut := newMockSUT("test-secret", false)
	srv := httptest.NewServer(sut.Handler())
	defer srv.Close()

	sub := evidence.Subject{
		Provider: "generic", MerchantRef: "m1", PaymentRef: "pay_dup",
		ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR",
	}
	a := scenario.DuplicateInitial(sub, false)
	a.Observe.PollIntervalMS = 20
	a.Observe.MaxWaitMS = 800
	a.Observe.StableRequiredReads = 2

	adap := witness.HTTPJSONBridge{Inner: &witness.HTTPJSON{BaseURL: srv.URL + "/state"}}
	res, err := scenario.RunLive(a, scenario.LiveOptions{
		WebhookURL: srv.URL + "/webhook", WebhookSecret: "test-secret", Witness: adap,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Overall.Code != verdict.Pass {
		t.Fatalf("want PASS got %s: %s evidence=%+v", res.Overall.Code, res.Overall.Message, res.Evidence.Derived)
	}
}

func TestLiveDuplicateBuggyFails(t *testing.T) {
	sut := newMockSUT("test-secret", true)
	srv := httptest.NewServer(sut.Handler())
	defer srv.Close()

	sub := evidence.Subject{
		Provider: "generic", MerchantRef: "m1", PaymentRef: "pay_bug",
		ExpectedAuthoritativeAmount: 10000, ExpectedAuthoritativeCurrency: "IRR",
	}
	a := scenario.DuplicateInitial(sub, false) // expectation: delta==1
	a.Observe.PollIntervalMS = 20
	a.Observe.MaxWaitMS = 800
	a.Observe.StableRequiredReads = 2

	adap := witness.HTTPJSONBridge{Inner: &witness.HTTPJSON{BaseURL: srv.URL + "/state"}}
	res, err := scenario.RunLive(a, scenario.LiveOptions{
		WebhookURL: srv.URL + "/webhook", WebhookSecret: "test-secret", Witness: adap,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Overall.Code != verdict.Fail {
		t.Fatalf("want FAIL got %s: %s", res.Overall.Code, res.Overall.Message)
	}
}
