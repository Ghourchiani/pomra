package witness

import "github.com/BTF-Kabir-2020/pomra/internal/evidence"

// Adapter is the Witness extension surface.
// New protocols (GraphQL, gRPC, Kafka observe, …) implement this.
// They must NOT become mandatory dependencies of the pomra core module.
type Adapter interface {
	Name() string
	Caps() evidence.Capabilities
	Snapshot(subject evidence.Subject) (evidence.Snapshot, error)
}

// LedgerAdapter exposes the in-process ledger as a Witness Adapter.
type LedgerAdapter struct{ L *Ledger }

func (a LedgerAdapter) Name() string                 { return "instrumentation" }
func (a LedgerAdapter) Caps() evidence.Capabilities  { return a.L.Caps() }
func (a LedgerAdapter) Snapshot(s evidence.Subject) (evidence.Snapshot, error) {
	return a.L.Snapshot(s), nil
}

// HTTPJSONBridge wraps HTTPJSON.
type HTTPJSONBridge struct{ Inner *HTTPJSON }

func (h HTTPJSONBridge) Name() string                { return "http_json" }
func (h HTTPJSONBridge) Caps() evidence.Capabilities { return h.Inner.Caps() }
func (h HTTPJSONBridge) Snapshot(s evidence.Subject) (evidence.Snapshot, error) {
	return h.Inner.Snapshot(s)
}

// SQLBridge wraps SQLReadonly.
type SQLBridge struct{ Inner *SQLReadonly }

func (s SQLBridge) Name() string                { return "sql" }
func (s SQLBridge) Caps() evidence.Capabilities { return s.Inner.Caps() }
func (s SQLBridge) Snapshot(sub evidence.Subject) (evidence.Snapshot, error) {
	return s.Inner.Snapshot(sub)
}

var (
	_ Adapter = LedgerAdapter{}
	_ Adapter = HTTPJSONBridge{}
	_ Adapter = SQLBridge{}
)
