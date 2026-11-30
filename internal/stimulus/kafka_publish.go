package stimulus

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

// KafkaPublish is an optional stimulus that POSTs to a customer-owned
// "publish bridge" HTTP endpoint (their producer sidecar). Pomra never
// hosts or dials Kafka brokers — same optional-first law as kafka_observe.
//
// Bridge request JSON:
//
//	{"topic":"…","key":"…","payload":<body>, "forged":bool}
type KafkaPublish struct {
	PublishURL string
	Topic      string
	KeyHeader  string
	Client     *http.Client
	Timeout    time.Duration
	Headers    map[string]string
}

func (k *KafkaPublish) Fire(body []byte, forged bool, repeat, workers int) (DeliveryResult, error) {
	if k.PublishURL == "" {
		return DeliveryResult{}, fmt.Errorf("kafka_stimulus optional: set --kafka-publish-url (your producer bridge)")
	}
	if err := validate.HTTPURL(k.PublishURL, validate.DefaultURLPolicy()); err != nil {
		return DeliveryResult{}, err
	}
	client := k.Client
	if client == nil {
		to := k.Timeout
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
	topic := k.Topic
	if topic == "" {
		topic = "pomra.stimulus"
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
		bridge := map[string]any{
			"topic":   topic,
			"payload": json.RawMessage(body),
			"forged":  forged,
		}
		if k.KeyHeader != "" {
			bridge["key"] = k.KeyHeader
		}
		wrapped, _ := json.Marshal(bridge)
		req, err := http.NewRequest(http.MethodPost, k.PublishURL, bytes.NewReader(wrapped))
		if err != nil {
			mu.Lock()
			sent++
			out.Error = err.Error()
			mu.Unlock()
			atomic.AddInt32(&inFlight, -1)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		for hk, hv := range k.Headers {
			req.Header.Set(hk, hv)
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
