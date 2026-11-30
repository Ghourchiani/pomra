package witness

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/BTF-Kabir-2020/pomra/internal/evidence"
	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

// GRPCJSON is the optional gRPC witness without pulling grpc-go into Core.
// It POSTs a JSON unary request to a customer-owned gRPC-JSON gateway /
// Envoy transcoder / custom HTTP bridge that returns pomraState.
//
// Request body:
//
//	{"provider","merchant_ref","payment_ref"}
//
// Response: same JSON shape as http_json (payment_status, credits, processing_complete).
type GRPCJSON struct {
	// Endpoint e.g. https://ledger.internal/pomra.v1.Ledger/GetState
	Endpoint string
	Client   *http.Client
	Headers  map[string]string
}

func (g *GRPCJSON) Name() string { return "grpc" }
func (g *GRPCJSON) Caps() evidence.Capabilities {
	return evidence.Capabilities{CreditsByRef: true, CreditAmounts: true, PaymentStatus: true, Completion: true, ReadOnly: true}
}

func (g *GRPCJSON) Snapshot(s evidence.Subject) (evidence.Snapshot, error) {
	if g.Endpoint == "" {
		return evidence.Snapshot{ScopeOK: false, Source: "grpc"}, fmt.Errorf("grpc optional: set endpoint (gRPC-JSON gateway URL)")
	}
	if err := validate.HTTPURL(g.Endpoint, validate.DefaultURLPolicy()); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "grpc"}, err
	}
	client := g.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second, CheckRedirect: limitRedirects}
	}
	payload, _ := json.Marshal(map[string]string{
		"provider":     s.Provider,
		"merchant_ref": s.MerchantRef,
		"payment_ref":  s.PaymentRef,
	})
	req, err := http.NewRequest(http.MethodPost, g.Endpoint, bytes.NewReader(payload))
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "grpc"}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	for k, v := range g.Headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "grpc"}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return evidence.Snapshot{ScopeOK: false, Source: "grpc"}, fmt.Errorf("grpc http %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, validate.MaxBodyBytes+1))
	if err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "grpc"}, err
	}
	if len(raw) > validate.MaxBodyBytes {
		return evidence.Snapshot{ScopeOK: false, Source: "grpc"}, fmt.Errorf("response too large")
	}
	var payloadOut struct {
		PaymentStatus string            `json:"payment_status"`
		Credits       []evidence.Credit `json:"credits"`
		Complete      bool              `json:"processing_complete"`
		// grpc-gateway sometimes nests under "result" / "state"
		Result *struct {
			PaymentStatus string            `json:"payment_status"`
			Credits       []evidence.Credit `json:"credits"`
			Complete      bool              `json:"processing_complete"`
		} `json:"result"`
		State *struct {
			PaymentStatus string            `json:"payment_status"`
			Credits       []evidence.Credit `json:"credits"`
			Complete      bool              `json:"processing_complete"`
		} `json:"state"`
	}
	if err := json.Unmarshal(raw, &payloadOut); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "grpc"}, err
	}
	status, credits, complete := payloadOut.PaymentStatus, payloadOut.Credits, payloadOut.Complete
	if payloadOut.Result != nil {
		status, credits, complete = payloadOut.Result.PaymentStatus, payloadOut.Result.Credits, payloadOut.Result.Complete
	}
	if payloadOut.State != nil {
		status, credits, complete = payloadOut.State.PaymentStatus, payloadOut.State.Credits, payloadOut.State.Complete
	}
	if err := validateWitnessPayload(status, credits); err != nil {
		return evidence.Snapshot{ScopeOK: false, Source: "grpc"}, err
	}
	snap := evidence.Snapshot{
		PaymentStatus: status,
		Credits:       credits,
		Complete:      complete,
		Source:        "grpc",
		ScopeOK:       true,
	}
	snap.Recalc()
	return snap, nil
}

// GRPCBridge wraps GRPCJSON as Adapter.
type GRPCBridge struct{ Inner *GRPCJSON }

func (g GRPCBridge) Name() string                { return "grpc" }
func (g GRPCBridge) Caps() evidence.Capabilities { return g.Inner.Caps() }
func (g GRPCBridge) Snapshot(s evidence.Subject) (evidence.Snapshot, error) {
	return g.Inner.Snapshot(s)
}

var (
	_ Adapter = (*GRPCJSON)(nil)
	_ Adapter = GRPCBridge{}
)
