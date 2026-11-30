package stimulus

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/provider"
)

// WebhookHTTP is the default OPTIONAL-to-configure stimulus (required for live SUT scans).
// Built-in instrumentation demos do not need it.
type WebhookHTTP struct {
	URL     string
	Secret  string
	Client  *http.Client
	Timeout time.Duration
}

type DeliveryResult struct {
	StatusCode  int
	Error       string
	MaxInFlight int
	Overlap     bool
	Sent        int
}

func (w *WebhookHTTP) Fire(body []byte, forged bool, repeat, workers int) (DeliveryResult, error) {
	if w.URL == "" {
		return DeliveryResult{}, fmt.Errorf("webhook stimulus: empty URL")
	}
	client := w.Client
	if client == nil {
		to := w.Timeout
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
		ts := provider.NowUnix()
		req, _ := http.NewRequest(http.MethodPost, w.URL, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		sig := provider.SignGeneric(w.Secret, string(body), ts)
		if forged {
			sig = "deadbeef"
		}
		req.Header.Set("X-Timestamp", fmt.Sprintf("%d", ts))
		req.Header.Set("X-Signature", sig)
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
