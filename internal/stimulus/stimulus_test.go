package stimulus_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BTF-Kabir-2020/pomra/internal/stimulus"
)

func TestAPIHTTP(t *testing.T) {
	var gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(204)
	}))
	defer srv.Close()
	a := &stimulus.APIHTTP{URL: srv.URL, Method: "PUT"}
	del, err := a.Fire([]byte(`{"ok":1}`), false, 2, 1)
	if err != nil || del.Sent != 2 || gotMethod != "PUT" {
		t.Fatalf("api: %+v err=%v method=%s", del, err, gotMethod)
	}
}

func TestKafkaPublishBridge(t *testing.T) {
	var topic string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		topic, _ = body["topic"].(string)
		w.WriteHeader(200)
	}))
	defer srv.Close()
	k := &stimulus.KafkaPublish{PublishURL: srv.URL, Topic: "payments.truth"}
	del, err := k.Fire([]byte(`{"payment_ref":"p1"}`), false, 1, 1)
	if err != nil || del.Sent != 1 || topic != "payments.truth" {
		t.Fatalf("kafka: %+v err=%v topic=%s", del, err, topic)
	}
}
