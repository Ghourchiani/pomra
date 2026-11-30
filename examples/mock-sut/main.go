// Minimal SUT for live Pomra demos: webhook + witness JSON.
// Defaults avoid crowded ports (not 3000/8080/18080). Every path/addr is overridable.
//
//	go run ./examples/mock-sut
//	go run ./examples/mock-sut -addr 127.0.0.1:19001 -webhook-path /hooks/pay -state-path /hooks/state
//	go run ./examples/mock-sut -unix /tmp/pomra-mock.sock
package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/BTF-Kabir-2020/pomra/internal/endpoints"
	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/provider"
)

func main() {
	addr := flag.String("addr", envOr("POMRA_MOCK_ADDR", endpoints.DefaultMockAddr), "listen host:port (ignored if -unix set)")
	unix := flag.String("unix", envOr("POMRA_MOCK_UNIX", ""), "listen on unix domain socket (optional)")
	secret := flag.String("secret", envOr("POMRA_SECRET", "test-secret"), "HMAC secret")
	webhookPath := flag.String("webhook-path", envOr("POMRA_WEBHOOK_PATH", endpoints.DefaultWebhookPath), "POST path for signed webhooks")
	statePath := flag.String("state-path", envOr("POMRA_STATE_PATH", endpoints.DefaultStatePath), "GET path for witness JSON")
	apiPath := flag.String("api-path", envOr("POMRA_API_PATH", endpoints.DefaultAPIPath), "optional POST path for api stimulus demos")
	buggy := flag.Bool("buggy", false, "accept duplicate credits (for FAIL demos)")
	flag.Parse()

	s := &sut{secret: *secret, buggy: *buggy, credits: map[string][]evidence.Credit{}, status: map[string]string{}}
	mux := http.NewServeMux()
	mux.HandleFunc(*webhookPath, s.webhook)
	mux.HandleFunc(*statePath, s.state)
	mux.HandleFunc(*apiPath, s.api)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	var ln net.Listener
	var err error
	if *unix != "" {
		_ = os.Remove(*unix)
		ln, err = net.Listen("unix", *unix)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("mock-sut unix=%s webhook=%s state=%s api=%s buggy=%v", *unix, *webhookPath, *statePath, *apiPath, *buggy)
	} else {
		ln, err = net.Listen("tcp", *addr)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("mock-sut addr=%s webhook=%s state=%s api=%s buggy=%v", *addr, *webhookPath, *statePath, *apiPath, *buggy)
	}
	log.Fatal(http.Serve(ln, mux))
}

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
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
	s.creditBody(body)
	w.WriteHeader(http.StatusOK)
}

func (s *sut) api(w http.ResponseWriter, r *http.Request) {
	// Unsigned API stimulus path — for --stimulus api labs
	body, _ := io.ReadAll(r.Body)
	s.creditBody(body)
	w.WriteHeader(http.StatusOK)
}

func (s *sut) creditBody(body []byte) {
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
		"payment_status":       st,
		"credits":              credits,
		"credit_count":         len(credits),
		"processing_complete":  true,
		"scope_ok":             true,
		"source":               "mock-sut",
	})
}
