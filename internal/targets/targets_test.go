package targets

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadJSONWrap(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.json")
	body := `{
  "targets": [
    {"id":"a","webhook_url":"https://a.example/h","witness_url":"https://a.example/s","secret":"sekret12"},
    {"id":"b-ip","webhook_url":"http://10.0.0.2/h","witness_url":"http://10.0.0.2/s","secret":"sekret12","allow_private":true}
  ]
}`
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	list, err := Load(p)
	if err != nil || len(list) != 2 || list[1].AllowPrivate != true {
		t.Fatalf("%+v %v", list, err)
	}
}

func TestLoadJSONL(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "t.jsonl")
	body := `{"id":"x","webhook_url":"https://x.test/h","witness_url":"https://x.test/s","secret":"sekret12"}
{"id":"y","stimulus":"api","api_url":"https://y.test/api","witness_url":"https://y.test/s"}
`
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	list, err := Load(p)
	if err != nil || len(list) != 2 || list[1].Stimulus != "api" {
		t.Fatalf("%+v %v", list, err)
	}
}

func TestDuplicateID(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(p, []byte(`{"targets":[
	  {"id":"a","webhook_url":"https://a/h","witness_url":"https://a/s","secret":"sekret12"},
	  {"id":"a","webhook_url":"https://b/h","witness_url":"https://b/s","secret":"sekret12"}
	]}`), 0o644)
	if _, err := Load(p); err == nil {
		t.Fatal("expected duplicate id error")
	}
}

func TestClampParallel(t *testing.T) {
	if ClampParallel(100, 10) != 10 {
		t.Fatal("cap to count")
	}
	if ClampParallel(0, 5) != 1 {
		t.Fatal("min 1")
	}
	if ClampParallel(64, 100) != 32 {
		t.Fatal("max 32")
	}
}
