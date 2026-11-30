// Package targets — optional multi-domain / multi-IP / hybrid live scan sets.
// One bad host never aborts the fleet: callers isolate per Target.
package targets

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Target is one live SUT endpoint set (domain, IP, or mix).
type Target struct {
	ID           string `json:"id"`
	WebhookURL   string `json:"webhook_url,omitempty"`
	WitnessURL   string `json:"witness_url,omitempty"`
	APIURL       string `json:"api_url,omitempty"`
	KafkaURL     string `json:"kafka_publish_url,omitempty"`
	Secret       string `json:"secret,omitempty"`
	Stimulus     string `json:"stimulus,omitempty"` // webhook|api|kafka
	AllowPrivate bool   `json:"allow_private,omitempty"`
	Note         string `json:"note,omitempty"`
}

type fileShape struct {
	Targets []Target `json:"targets"`
}

// Load reads JSON `{"targets":[...]}` or JSONL (one target object per line).
func Load(path string) ([]Target, error) {
	if path == "" {
		return nil, fmt.Errorf("targets: path required")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	trim := strings.TrimSpace(string(raw))
	if trim == "" {
		return nil, fmt.Errorf("targets: empty file")
	}
	// Array or object with targets key
	if strings.HasPrefix(trim, "{") {
		var wrap fileShape
		if err := json.Unmarshal(raw, &wrap); err == nil && len(wrap.Targets) > 0 {
			return normalize(wrap.Targets)
		}
		// single target object
		var one Target
		if err := json.Unmarshal(raw, &one); err == nil && (one.WebhookURL != "" || one.WitnessURL != "" || one.APIURL != "") {
			return normalize([]Target{one})
		}
	}
	if strings.HasPrefix(trim, "[") {
		var list []Target
		if err := json.Unmarshal(raw, &list); err != nil {
			return nil, err
		}
		return normalize(list)
	}
	// JSONL
	var list []Target
	sc := bufio.NewScanner(strings.NewReader(trim))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var t Target
		if err := json.Unmarshal([]byte(line), &t); err != nil {
			return nil, fmt.Errorf("targets: line %d: %w", lineNo, err)
		}
		list = append(list, t)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return normalize(list)
}

func normalize(in []Target) ([]Target, error) {
	if len(in) == 0 {
		return nil, fmt.Errorf("targets: no entries")
	}
	if len(in) > 256 {
		return nil, fmt.Errorf("targets: too many entries (%d; max 256)", len(in))
	}
	out := make([]Target, 0, len(in))
	seen := map[string]bool{}
	for i, t := range in {
		t.ID = strings.TrimSpace(t.ID)
		if t.ID == "" {
			t.ID = fmt.Sprintf("t%d", i+1)
		}
		if seen[t.ID] {
			return nil, fmt.Errorf("targets: duplicate id %q", t.ID)
		}
		seen[t.ID] = true
		if t.WitnessURL == "" {
			return nil, fmt.Errorf("targets: %s: witness_url required", t.ID)
		}
		stim := strings.ToLower(strings.TrimSpace(t.Stimulus))
		if stim == "" {
			stim = "webhook"
		}
		t.Stimulus = stim
		switch stim {
		case "webhook":
			if t.WebhookURL == "" {
				return nil, fmt.Errorf("targets: %s: webhook_url required for webhook stimulus", t.ID)
			}
			if t.Secret == "" {
				return nil, fmt.Errorf("targets: %s: secret required for webhook stimulus", t.ID)
			}
		case "api":
			if t.APIURL == "" && t.WebhookURL == "" {
				return nil, fmt.Errorf("targets: %s: api_url required", t.ID)
			}
		case "kafka":
			if t.KafkaURL == "" {
				return nil, fmt.Errorf("targets: %s: kafka_publish_url required", t.ID)
			}
		default:
			return nil, fmt.Errorf("targets: %s: unknown stimulus %q", t.ID, stim)
		}
		out = append(out, t)
	}
	return out, nil
}

// ClampParallel bounds fan-out (DoS guard).
func ClampParallel(n, count int) int {
	if n < 1 {
		n = 1
	}
	if n > 32 {
		n = 32
	}
	if n > count {
		n = count
	}
	return n
}

// PickIndex returns a single target for Kubernetes Indexed Jobs (0-based).
func PickIndex(list []Target, index int) ([]Target, error) {
	if index < 0 || index >= len(list) {
		return nil, fmt.Errorf("targets: index %d out of range [0,%d)", index, len(list))
	}
	return []Target{list[index]}, nil
}

// FilterID keeps only matching id (empty id = unchanged).
func FilterID(list []Target, id string) ([]Target, error) {
	if id == "" {
		return list, nil
	}
	for _, t := range list {
		if t.ID == id {
			return []Target{t}, nil
		}
	}
	return nil, fmt.Errorf("targets: id %q not found", id)
}
