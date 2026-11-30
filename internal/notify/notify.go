package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

// Level for optional structured logs. Default sink = stderr JSON lines.
// Alerting is opt-in; never blocks Core if sinks fail (best-effort).

type Level string

const (
	Debug Level = "debug"
	Info  Level = "info"
	Warn  Level = "warn"
	Error Level = "error"
	Alert Level = "alert" // high-signal: FAIL / config fatal
)

type Event struct {
	TS      time.Time      `json:"ts"`
	Level   Level          `json:"level"`
	Msg     string         `json:"msg"`
	RunID   string         `json:"run_id,omitempty"`
	Scene   string         `json:"scenario,omitempty"`
	Code    string         `json:"verdict,omitempty"`
	Exit    int            `json:"exit_code,omitempty"`
	Extra   map[string]any `json:"extra,omitempty"`
}

// Config is fully optional — empty Config logs nowhere extra (CLI still prints reports).
type Config struct {
	Enabled     bool   `json:"enabled"`
	MinLevel    Level  `json:"min_level"` // debug|info|warn|error|alert
	StderrJSON  bool   `json:"stderr_json"`
	FilePath    string `json:"file_path,omitempty"`
	WebhookURL  string `json:"webhook_url,omitempty"` // alert sink (Slack/Discord/custom)
	AlertOnFail bool   `json:"alert_on_fail"`         // emit alert when verdict FAIL
	AlertOnInc  bool   `json:"alert_on_inconclusive"`
}

func DefaultConfig() Config {
	return Config{
		Enabled:     false,
		MinLevel:    Info,
		StderrJSON:  false,
		AlertOnFail: true,
	}
}

type Bus struct {
	mu  sync.Mutex
	cfg Config
	w   io.Writer // file
}

func New(cfg Config) *Bus {
	b := &Bus{cfg: cfg}
	if cfg.Enabled && cfg.FilePath != "" {
		f, err := os.OpenFile(cfg.FilePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err == nil {
			b.w = f
		}
	}
	return b
}

func (b *Bus) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if c, ok := b.w.(io.Closer); ok {
		_ = c.Close()
	}
}

func (b *Bus) Log(ev Event) {
	if b == nil || !b.cfg.Enabled {
		return
	}
	if ev.TS.IsZero() {
		ev.TS = time.Now().UTC()
	}
	if !levelOK(b.cfg.MinLevel, ev.Level) {
		return
	}
	raw, _ := json.Marshal(ev)
	raw = append(raw, '\n')
	if b.cfg.StderrJSON {
		_, _ = os.Stderr.Write(raw)
	}
	b.mu.Lock()
	if b.w != nil {
		_, _ = b.w.Write(raw)
	}
	b.mu.Unlock()
	if ev.Level == Alert && b.cfg.WebhookURL != "" {
		go postWebhook(b.cfg.WebhookURL, raw)
	}
}

func (b *Bus) Info(msg string, extra map[string]any) {
	b.Log(Event{Level: Info, Msg: msg, Extra: extra})
}

func (b *Bus) Verdict(scene, code string, exit int, runID string) {
	if b == nil || !b.cfg.Enabled {
		return
	}
	lvl := Info
	if code == "FAIL" && b.cfg.AlertOnFail {
		lvl = Alert
	} else if code == "INCONCLUSIVE" && b.cfg.AlertOnInc {
		lvl = Alert
	} else if code == "FAIL" {
		lvl = Error
	}
	b.Log(Event{Level: lvl, Msg: "scenario_verdict", Scene: scene, Code: code, Exit: exit, RunID: runID})
}

func levelOK(min, have Level) bool {
	order := map[Level]int{Debug: 0, Info: 1, Warn: 2, Error: 3, Alert: 4}
	return order[have] >= order[min]
}

func postWebhook(url string, body []byte) {
	client := &http.Client{Timeout: 3 * time.Second}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
}

// ParseConfigMap reads notify.* keys from a flat flag/profile map.
func ParseConfigMap(m map[string]string) Config {
	c := DefaultConfig()
	if v := strings.ToLower(m["log"]); v == "1" || v == "true" || v == "on" {
		c.Enabled = true
		c.StderrJSON = true
	}
	if v := m["log-file"]; v != "" {
		c.Enabled = true
		c.FilePath = v
	}
	if v := m["alert-webhook"]; v != "" {
		if err := validate.HTTPURL(v, validate.URLPolicy{AllowLoopback: true, AllowPrivate: true}); err == nil {
			c.Enabled = true
			c.WebhookURL = v
			c.AlertOnFail = true
		}
	}
	if v := m["log-level"]; v != "" {
		c.MinLevel = Level(strings.ToLower(v))
	}
	if v := m["alert-on-inconclusive"]; v == "1" || v == "true" {
		c.AlertOnInc = true
	}
	return c
}

func ExplainSinks() string {
	return fmt.Sprintf("optional log/alert: --log --log-file PATH --alert-webhook URL --log-level info|warn|error|alert")
}
