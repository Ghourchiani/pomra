package fire

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
)

func TestFireDetectsDuplicateSideEffect(t *testing.T) {
	dir := t.TempDir()
	counterFile := filepath.Join(dir, "credits")
	_ = os.WriteFile(counterFile, []byte("0\n"), 0o600)

	var mu sync.Mutex
	var n atomic.Int64
	// Buggy handler: every delivery credits, no dedupe.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		cur := n.Add(1)
		_ = os.WriteFile(counterFile, []byte(strconv.FormatInt(cur, 10)+"\n"), 0o600)
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	rep, err := Run(Options{
		URL:         srv.URL,
		ProviderID:  "generic",
		Secret:      "s",
		Repeat:      2,
		Concurrency: 3,
		VerifyCmd:   "cat " + strconv.Quote(counterFile),
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Outcome.ExitCode != 2 {
		t.Fatalf("expected unsafe duplicate, got %+v", rep.Outcome)
	}
}

func TestFirePassWithIdempotentHandler(t *testing.T) {
	dir := t.TempDir()
	counterFile := filepath.Join(dir, "credits")
	_ = os.WriteFile(counterFile, []byte("0\n"), 0o600)

	seen := map[string]bool{}
	var mu sync.Mutex
	var n atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Pomra-Event-Id")
		mu.Lock()
		defer mu.Unlock()
		if !seen[id] {
			seen[id] = true
			cur := n.Add(1)
			_ = os.WriteFile(counterFile, []byte(strconv.FormatInt(cur, 10)+"\n"), 0o600)
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()

	rep, err := Run(Options{
		URL:         srv.URL,
		ProviderID:  "generic",
		Secret:      "s",
		Repeat:      3,
		Concurrency: 4,
		VerifyCmd:   "cat " + strconv.Quote(counterFile),
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Outcome.ExitCode != 0 {
		t.Fatalf("expected PASS, got %+v", rep.Outcome)
	}
}
