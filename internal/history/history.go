// Package history — optional JSONL run log for scans/demos.
// Disabled unless --history-file is set or POMRA_HISTORY_FILE is non-empty.
package history

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Record is one append-only run line.
type Record struct {
	TS        string `json:"ts"`
	Command   string `json:"command"`
	Scenario  string `json:"scenario,omitempty"`
	Overall   string `json:"overall,omitempty"`
	ExitCode  int    `json:"exit_code"`
	Webhook   string `json:"webhook_url,omitempty"`
	Witness   string `json:"witness_url,omitempty"`
	Note      string `json:"note,omitempty"`
}

func DefaultPath() string {
	if v := os.Getenv("POMRA_HISTORY_FILE"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".pomra", "history.jsonl")
}

func Append(path string, rec Record) error {
	if path == "" {
		return nil // history off
	}
	if rec.TS == "" {
		rec.TS = time.Now().UTC().Format(time.RFC3339)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	return enc.Encode(rec)
}

func List(path string, limit int) ([]Record, error) {
	if path == "" {
		path = DefaultPath()
	}
	if path == "" {
		return nil, fmt.Errorf("history: no path (set --history-file or POMRA_HISTORY_FILE)")
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	var all []Record
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var r Record
		if err := json.Unmarshal(line, &r); err != nil {
			continue
		}
		all = append(all, r)
	}
	if limit > 0 && len(all) > limit {
		all = all[len(all)-limit:]
	}
	return all, sc.Err()
}

func Clear(path string) error {
	if path == "" {
		path = DefaultPath()
	}
	if path == "" {
		return fmt.Errorf("history: no path")
	}
	return os.WriteFile(path, nil, 0o644)
}
