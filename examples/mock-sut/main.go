// Minimal SUT for live Pomra demos: webhook + witness JSON.
// Usage:
//
//	go run ./examples/mock-sut -addr :18080 -secret test-secret
//	pomra scan --scenario duplicate_initial \
//	  --webhook-url http://127.0.0.1:18080/webhook \
//	  --witness-url http://127.0.0.1:18080/state \
//	  --secret test-secret
package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/provider"
)

func main() {
	addr := flag.String("addr", ":18080", "listen address")
	secret := flag.String("secret", "test-secret", "HMAC secret")
	buggy := flag.Bool("buggy", false, "accept duplicate credits (for FAIL demos)")
	flag.Parse()

	s := &sut{secret: *secret, buggy: *buggy, credits: map[string][]evidence.Credit{}, status: map[string]string{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/webhook", s.webhook)
	mux.HandleFunc("/state", s.state)
	log.Printf("mock-sut on %s secret=%s buggy=%v", *addr, *secret, *buggy)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

type sut struct {
	mu      sync.Mutex
	secret  string
	buggy   bool
	credits map[string][]evidence.Credit
	status  map[string]string
}

func (s *sut) webhook(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	ts, _ := strconv.ParseInt(r.Header.Get("X-Timestamp"), 10, 64)
	ok, reason := provider.VerifyGeneric(s.secret, string(body), r.Header.Get("X-Signature"), ts, provider.NowUnix(), 300)
	if !ok {
		http.Error(w, reason, http.StatusUnauthorized)
		return
	}
	var p struct {
		PaymentRef string `json:"payment_ref"`
		Amount     int64  `json:"amount"`
		Currency   string `json:"currency"`
	}
	_ = json.Unmarshal(body, &p)
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.credits[p.PaymentRef]
	if len(cur) == 0 || s.buggy {
		id := "c_" + p.PaymentRef + "_" + strconv.Itoa(len(cur)+1)
		s.credits[p.PaymentRef] = append(cur, evidence.Credit{CreditID: id, Amount: p.Amount, Currency: p.Currency})
		s.status[p.PaymentRef] = "credited"
	}
	w.WriteHeader(http.StatusOK)
}

func (s *sut) state(w http.ResponseWriter, r *http.Request) {
	ref := r.URL.Query().Get("payment_ref")
	s.mu.Lock()
	defer s.mu.Unlock()
	credits := s.credits[ref]
	if credits == nil {
		credits = []evidence.Credit{}
	}
	st := s.status[ref]
	if st == "" {
		st = "pending"
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"payment_status": st, "credits": credits, "processing_complete": true,
	})
}
