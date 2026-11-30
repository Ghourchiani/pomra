// Package fire is LEGACY (prototype HTTP fire + --verify-cmd).
// Do not extend. Use internal/stimulus (webhook) + Witness adapters + scenario.RunLive.
package fire

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/BTF-Kabir-2020/pomra/internal/outcome"
	"github.com/BTF-Kabir-2020/pomra/internal/provider"
)

type Options struct {
	URL          string
	ProviderID   string
	Secret       string
	Repeat       int
	Concurrency  int
	VerifyCmd    string
	MaxSkewSec   int64
	Timeout      time.Duration
	Amount       int64
	Currency     string
}

type Delivery struct {
	EventID    string `json:"event_id"`
	StatusCode int    `json:"status_code"`
	Error      string `json:"error,omitempty"`
}

type Report struct {
	Provider   string           `json:"provider"`
	Deliveries []Delivery       `json:"deliveries"`
	Outcome    outcome.Result   `json:"outcome"`
}

func Run(opts Options) (Report, error) {
	if opts.Repeat < 1 {
		opts.Repeat = 1
	}
	if opts.Concurrency < 1 {
		opts.Concurrency = 1
	}
	if opts.Timeout == 0 {
		opts.Timeout = 5 * time.Second
	}
	if opts.MaxSkewSec == 0 {
		opts.MaxSkewSec = 300
	}
	if opts.Amount == 0 {
		opts.Amount = 10000
	}
	if opts.Currency == "" {
		opts.Currency = "IRR"
	}

	p, err := provider.Get(opts.ProviderID)
	if err != nil {
		return Report{}, err
	}

	var before int64
	if opts.VerifyCmd != "" {
		before, err = outcome.RunVerifyCmd(opts.VerifyCmd)
		if err != nil {
			return Report{}, fmt.Errorf("%w", err)
		}
	}

	ev := provider.NewEvent("evt_"+uuid.NewString()[:8], "payment.captured", opts.Amount, opts.Currency)
	bodyBytes, _ := json.Marshal(ev)
	body := string(bodyBytes)

	client := &http.Client{Timeout: opts.Timeout}
	deliveries := make([]Delivery, 0, opts.Repeat*opts.Concurrency)
	var mu sync.Mutex
	acks := 0

	sendOne := func() {
		ts := provider.NowUnix()
		req, _ := http.NewRequest(http.MethodPost, opts.URL, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Pomra-Event-Id", ev.ID)

		switch p.ID {
		case "stripe":
			req.Header.Set("Stripe-Signature", provider.SignStripe(opts.Secret, body, ts))
		case "generic":
			req.Header.Set("X-Timestamp", fmt.Sprintf("%d", ts))
			req.Header.Set("X-Signature", provider.SignGeneric(opts.Secret, body, ts))
		default:
			// verify_api providers: unsigned callback simulation
			req.Header.Set("X-Pomra-Kind", string(p.Kind))
		}

		d := Delivery{EventID: ev.ID}
		resp, err := client.Do(req)
		if err != nil {
			d.Error = err.Error()
		} else {
			d.StatusCode = resp.StatusCode
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				mu.Lock()
				acks++
				mu.Unlock()
			}
		}
		mu.Lock()
		deliveries = append(deliveries, d)
		mu.Unlock()
	}

	// Sequential rounds of concurrent copies (models retry + race).
	for round := 0; round < opts.Repeat; round++ {
		var wg sync.WaitGroup
		for c := 0; c < opts.Concurrency; c++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sendOne()
			}()
		}
		wg.Wait()
	}

	var after int64
	if opts.VerifyCmd != "" {
		after, err = outcome.RunVerifyCmd(opts.VerifyCmd)
		if err != nil {
			return Report{}, err
		}
	} else {
		// Without a witness, we can only report delivery stats (not PASS/FAIL money).
		after = before
	}

	unique := 1
	total := opts.Repeat * opts.Concurrency
	res := outcome.Evaluate(unique, total, acks, before, after)
	if opts.VerifyCmd == "" {
		res.Verdict = outcome.Pass
		res.ExitCode = 0
		res.Message = "no --verify-cmd; delivery-only run (not an outcome proof)"
	}

	return Report{
		Provider:   p.ID,
		Deliveries: deliveries,
		Outcome:    res,
	}, nil
}
