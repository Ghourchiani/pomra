package witness

import "fmt"

// Catalog of Witness adapters: built-in vs optional/planned.
// Customers enable what they need; nothing is mandatory beyond instrumentation for demos.

type AdapterInfo struct {
	Name        string `json:"name"`
	Status      string `json:"status"` // complete | interface_ready | planned
	Kind        string `json:"kind"`   // witness
	Description string `json:"description"`
	Optional    bool   `json:"optional"`
}

func Catalog() []AdapterInfo {
	return []AdapterInfo{
		{Name: "instrumentation", Status: "complete", Kind: "witness", Description: "In-process ledger for demos/tests", Optional: false},
		{Name: "http_json", Status: "complete", Kind: "witness", Description: "Read-only HTTP JSON state endpoint", Optional: true},
		{Name: "sql", Status: "complete", Kind: "witness", Description: "SELECT-only SQL witness (customer supplies driver/DSN)", Optional: true},
		{Name: "graphql", Status: "complete", Kind: "witness", Description: "GraphQL query → pomraState JSON", Optional: true},
		{Name: "grpc", Status: "complete", Kind: "witness", Description: "gRPC-JSON gateway / Envoy transcoder (no grpc-go in Core)", Optional: true},
		{Name: "kafka_observe", Status: "complete", Kind: "witness", Description: "HTTP snapshot from customer's Kafka consumer (no broker hosting)", Optional: true},
		{Name: "rabbit_observe", Status: "complete", Kind: "witness", Description: "HTTP snapshot from customer's Rabbit consumer", Optional: true},
		{Name: "redis_observe", Status: "complete", Kind: "witness", Description: "RESP GET of witness JSON key (no redis client dep)", Optional: true},
		{Name: "webhook_stimulus", Status: "complete", Kind: "stimulus", Description: "HTTP POST callbacks (default stimulus)", Optional: false},
		{Name: "api_stimulus", Status: "complete", Kind: "stimulus", Description: "Generic REST/API stimulus (--stimulus api --api-url)", Optional: true},
		{Name: "kafka_stimulus", Status: "complete", Kind: "stimulus", Description: "Publish via customer producer bridge (--kafka-publish-url)", Optional: true},
		{Name: "wordpress_http_json", Status: "example", Kind: "witness", Description: "WP REST sketch in examples/wordpress (customer enables)", Optional: true},
		{Name: "node_http_json", Status: "example", Kind: "witness", Description: "Express sketch in examples/node-express (customer enables)", Optional: true},
	}
}

func Lookup(name string) (AdapterInfo, error) {
	for _, a := range Catalog() {
		if a.Name == name {
			return a, nil
		}
	}
	return AdapterInfo{}, fmt.Errorf("unknown adapter %q", name)
}
