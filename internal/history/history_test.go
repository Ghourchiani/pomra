package history

import (
	"path/filepath"
	"testing"
)

func TestAppendListClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.jsonl")
	if err := Append(path, Record{Command: "scan", Overall: "FAIL", ExitCode: 2}); err != nil {
		t.Fatal(err)
	}
	if err := Append(path, Record{Command: "wow", Overall: "FAIL", ExitCode: 2}); err != nil {
		t.Fatal(err)
	}
	recs, err := List(path, 10)
	if err != nil || len(recs) != 2 {
		t.Fatalf("%d %v", len(recs), err)
	}
	if err := Clear(path); err != nil {
		t.Fatal(err)
	}
	recs, err = List(path, 10)
	if err != nil || len(recs) != 0 {
		t.Fatalf("after clear %d %v", len(recs), err)
	}
}
