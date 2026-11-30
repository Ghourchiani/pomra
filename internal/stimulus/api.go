package stimulus

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

// APIHTTP is an optional generic REST stimulus (not webhook-signature constrained).
// Use when the SUT accepts a custom API path (confirm, capture, notify) instead of
// a classic payment-provider webhook.
type APIHTTP struct {
	URL     string
	Method  string // default POST
	Headers map[string]string
	Client  *http.Client
	Timeout time.Duration
}

func (a *APIHTTP) Fire(body []byte, forged bool, repeat, workers int) (DeliveryResult, error) {
	if a.URL == "" {
		return DeliveryResult{}, fmt.Errorf("api stimulus optional: set --api-url")
	}
	if err := validate.HTTPURL(a.URL, validate.DefaultURLPolicy()); err != nil {
		return DeliveryResult{}, err
	}
	method := strings.ToUpper(strings.TrimSpace(a.Method))
	if method == "" {
		method = http.MethodPost
	}
	client := a.Client
	if client == nil {
		to := a.Timeout
		if to == 0 {
			to = 5 * time.Second
		}
		client = &http.Client{Timeout: to}
	}
	if repeat < 1 {
		repeat = 1
	}
	if workers < 1 {
		workers = 1
	}
	var inFlight, maxInFlight int32
	var overlap uint32
	var wg sync.WaitGroup
	sent := 0
	var mu sync.Mutex
	out := DeliveryResult{}

	sendOne := func() {
		cur := atomic.AddInt32(&inFlight, 1)
		for {
			old := atomic.LoadInt32(&maxInFlight)
			if cur <= old || atomic.CompareAndSwapInt32(&maxInFlight, old, cur) {
				break
			}
		}
		if cur > 1 {
			atomic.StoreUint32(&overlap, 1)
		}
		req, err := http.NewRequest(method, a.URL, bytes.NewReader(body))
		if err != nil {
			mu.Lock()
			sent++
			out.Error = err.Error()
			mu.Unlock()
			atomic.AddInt32(&inFlight, -1)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		for k, v := range a.Headers {
			req.Header.Set(k, v)
		}
		if forged {
			// Mark intentionally bad payloads for SUT tests.
			req.Header.Set("X-Pomra-Forged", "1")
			req.Header.Set("Authorization", "Bearer deadbeef")
		}
		resp, err := client.Do(req)
		mu.Lock()
		sent++
		if err != nil {
			out.Error = err.Error()
		} else {
			out.StatusCode = resp.StatusCode
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}
		mu.Unlock()
		atomic.AddInt32(&inFlight, -1)
	}

	for r := 0; r < repeat; r++ {
		for wkr := 0; wkr < workers; wkr++ {
			wg.Add(1)
			go func() { defer wg.Done(); sendOne() }()
		}
		if workers == 1 {
			wg.Wait()
		}
	}
	wg.Wait()
	out.Sent = sent
	out.MaxInFlight = int(atomic.LoadInt32(&maxInFlight))
	out.Overlap = atomic.LoadUint32(&overlap) == 1
	return out, nil
}
