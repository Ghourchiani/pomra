package witness_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/witness"
	_ "modernc.org/sqlite"
)

func TestHTTPJSONWitness(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"payment_status":      "credited",
			"credits":             []map[string]any{{"credit_id": "c1", "amount": 10000, "currency": "IRR"}},
			"processing_complete": true,
		})
	}))
	defer srv.Close()
	h := &witness.HTTPJSON{BaseURL: srv.URL}
	snap, err := h.Snapshot(evidence.Subject{Provider: "generic", MerchantRef: "m", PaymentRef: "p"})
	if err != nil || !snap.ScopeOK || snap.CreditCount != 1 {
		t.Fatalf("http_json: %+v err=%v", snap, err)
	}
}

func TestGraphQLWitness(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"pomraState": map[string]any{
					"payment_status":      "credited",
					"credits":             []map[string]any{{"credit_id": "g1", "amount": 500, "currency": "IRR"}},
					"processing_complete": true,
				},
			},
		})
	}))
	defer srv.Close()
	g := &witness.GraphQLWitness{
		Endpoint: srv.URL,
		Query:    `query($payment_ref:String!){ pomraState(payment_ref:$payment_ref){ payment_status credits{credit_id amount currency} processing_complete } }`,
	}
	snap, err := g.Snapshot(evidence.Subject{PaymentRef: "p"})
	if err != nil || snap.CreditCount != 1 || snap.Source != "graphql" {
		t.Fatalf("graphql: %+v err=%v", snap, err)
	}
}

func TestSQLReadonlySQLite(t *testing.T) {
	db, err := sql.Open("sqlite", "file:pomra_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE credits(
		credit_id TEXT, amount INT, currency TEXT, payment_status TEXT, processing_complete INT,
		provider TEXT, merchant_ref TEXT, payment_ref TEXT)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO credits VALUES('c1',10000,'IRR','credited',1,'generic','m1','pay1')`)
	if err != nil {
		t.Fatal(err)
	}
	s := &witness.SQLReadonly{
		DB: db,
		Query: `SELECT credit_id, amount, currency, payment_status, processing_complete
		        FROM credits WHERE provider=? AND merchant_ref=? AND payment_ref=?`,
	}
	if err := s.ValidateQuery(); err != nil {
		t.Fatal(err)
	}
	snap, err := s.Snapshot(evidence.Subject{Provider: "generic", MerchantRef: "m1", PaymentRef: "pay1"})
	if err != nil || snap.CreditCount != 1 || snap.PaymentStatus != "credited" {
		t.Fatalf("sql: %+v err=%v", snap, err)
	}
}

func TestSQLRejectsMutatingAndUnion(t *testing.T) {
	s := &witness.SQLReadonly{
		Query: `SELECT credit_id, amount, currency, payment_status, processing_complete FROM credits WHERE provider=? AND merchant_ref=? AND payment_ref=?`,
	}
	if err := s.ValidateQuery(); err != nil {
		t.Fatal(err)
	}
	s.Query = "DELETE FROM credits"
	if err := s.ValidateQuery(); err == nil {
		t.Fatal("expected reject delete")
	}
	s.Query = `SELECT a,b,c,d,e FROM t WHERE provider=? AND merchant_ref=? AND payment_ref=? UNION SELECT 1,2,3,4,5`
	if err := s.ValidateQuery(); err == nil {
		t.Fatal("expected reject union")
	}
}

func TestKafkaRabbitSnapshotHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"payment_status": "pending", "credits": []any{}, "processing_complete": true,
		})
	}))
	defer srv.Close()
	k := &witness.KafkaObserve{SnapshotURL: srv.URL}
	snap, err := k.Snapshot(evidence.Subject{PaymentRef: "x"})
	if err != nil || !snap.ScopeOK {
		t.Fatalf("kafka: %v %+v", err, snap)
	}
	r := &witness.RabbitObserve{SnapshotURL: srv.URL}
	snap, err = r.Snapshot(evidence.Subject{PaymentRef: "x"})
	if err != nil || !snap.ScopeOK {
		t.Fatalf("rabbit: %v %+v", err, snap)
	}
}

func TestCatalogLookup(t *testing.T) {
	if _, err := witness.Lookup("http_json"); err != nil {
		t.Fatal(err)
	}
	if _, err := witness.Lookup("nope"); err == nil {
		t.Fatal("expected error")
	}
}

func TestGRPCJSONWitness(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method %s", r.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"payment_status": "credited",
			"credits": []map[string]any{
				{"credit_id": "g1", "amount": 10000, "currency": "IRR"},
			},
			"processing_complete": true,
		})
	}))
	defer srv.Close()
	g := &witness.GRPCJSON{Endpoint: srv.URL}
	snap, err := g.Snapshot(evidence.Subject{Provider: "generic", MerchantRef: "m", PaymentRef: "p"})
	if err != nil || !snap.ScopeOK || snap.CreditCount != 1 || snap.Source != "grpc" {
		t.Fatalf("grpc: %+v err=%v", snap, err)
	}
}

func TestNoPlannedAdaptersLeft(t *testing.T) {
	for _, a := range witness.Catalog() {
		if a.Status == "planned" {
			t.Fatalf("adapter still planned: %s", a.Name)
		}
	}
}
