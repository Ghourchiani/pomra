package capability

// Catalog is the monster extension spine.
// Rule: NOTHING outside the Go binary core is mandatory.
// Kafka/Redis/SQL/GraphQL/PayPal/SARIF/… are opt-in capabilities.

type Level string

const (
	Core     Level = "core"     // always present in the binary
	Optional Level = "optional" // enabled only when user configures
	Planned  Level = "planned"  // contract reserved, not shipped
)

type Cap struct {
	ID          string `json:"id"`
	Level       Level  `json:"level"`
	Kind        string `json:"kind"` // engine|witness|stimulus|provider|export|sdk|locale
	Mandatory   bool   `json:"mandatory"` // ALWAYS false except binary itself
	Description string `json:"description"`
	EnableHint  string `json:"enable_hint,omitempty"`
}

func All() []Cap {
	return []Cap{
		{ID: "engine.evidence_verdict", Level: Core, Kind: "engine", Mandatory: false, Description: "Evidence→Verdict pipeline (always in binary, no external deps)"},
		{ID: "engine.panic_guard", Level: Core, Kind: "engine", Mandatory: false, Description: "Recover panics in CLI/runners → exit 1 or INCONCLUSIVE (no process crash cascade)"},
		{ID: "engine.instrumentation", Level: Core, Kind: "engine", Mandatory: false, Description: "Offline in-process ledger for demo/CI without SUT"},
		{ID: "stimulus.webhook_http", Level: Core, Kind: "stimulus", Mandatory: false, Description: "Default HTTP webhook stimulus (used only in live mode)"},
		{ID: "stimulus.api", Level: Optional, Kind: "stimulus", Mandatory: false, Description: "Generic REST stimulus profiles", EnableHint: "--stimulus api --api-url"},
		{ID: "stimulus.kafka_publish", Level: Optional, Kind: "stimulus", Mandatory: false, Description: "Publish via customer producer bridge (never host a broker)", EnableHint: "--stimulus kafka --kafka-publish-url"},

		{ID: "witness.http_json", Level: Optional, Kind: "witness", Mandatory: false, Description: "HTTP JSON state endpoint", EnableHint: "--witness-url"},
		{ID: "witness.sql", Level: Optional, Kind: "witness", Mandatory: false, Description: "SELECT-only SQL", EnableHint: "customer DSN + query"},
		{ID: "witness.graphql", Level: Optional, Kind: "witness", Mandatory: false, Description: "GraphQL pomraState", EnableHint: "endpoint+query"},
		{ID: "witness.kafka_observe", Level: Optional, Kind: "witness", Mandatory: false, Description: "HTTP snapshot from customer's Kafka consumer", EnableHint: "snapshot_url"},
		{ID: "witness.rabbit_observe", Level: Optional, Kind: "witness", Mandatory: false, Description: "HTTP snapshot from customer's Rabbit consumer", EnableHint: "snapshot_url"},
		{ID: "witness.redis_observe", Level: Optional, Kind: "witness", Mandatory: false, Description: "RESP GET witness JSON", EnableHint: "addr+key_tmpl"},
		{ID: "witness.grpc", Level: Optional, Kind: "witness", Mandatory: false, Description: "gRPC-JSON gateway witness", EnableHint: "--witness grpc --witness-url"},

		{ID: "platform.linux", Level: Core, Kind: "engine", Mandatory: false, Description: "Native Linux amd64/arm64 binary"},
		{ID: "platform.macos", Level: Optional, Kind: "engine", Mandatory: false, Description: "macOS Intel + Apple Silicon (native build or darwin release artifacts)", EnableHint: "make build · or download pomra-*-darwin-*"},
		{ID: "platform.windows", Level: Optional, Kind: "engine", Mandatory: false, Description: "Windows amd64 .exe (cross-build / build.ps1)", EnableHint: "scripts/build.ps1 or make build-windows"},
		{ID: "platform.docker", Level: Optional, Kind: "engine", Mandatory: false, Description: "Container image + compose with mock-sut", EnableHint: "docker compose up"},
		{ID: "platform.k8s", Level: Optional, Kind: "engine", Mandatory: false, Description: "Optional Kubernetes Job/Deployment manifests", EnableHint: "kubectl apply -k deploy/kubernetes"},
		{ID: "platform.fleet_scan", Level: Optional, Kind: "engine", Mandatory: false, Description: "Multi-domain/IP/hybrid targets file + parallel fan-out; one bad host ≠ abort fleet", EnableHint: "--targets-file · --targets-parallel · job-scan-fleet*.yaml"},
		{ID: "platform.load_balancer", Level: Optional, Kind: "engine", Mandatory: false, Description: "Optional nginx LB lab in front of multi mock-sut (or point URLs at your cloud LB)", EnableHint: "docker compose -f docker-compose.lb.yml up"},
		{ID: "platform.unix_socket", Level: Optional, Kind: "engine", Mandatory: false, Description: "Dial unix domain socket for live HTTP (--unix-socket)", EnableHint: "--unix-socket /path.sock"},
		{ID: "platform.windows_cmd", Level: Optional, Kind: "engine", Mandatory: false, Description: "Windows CMD build.bat (no PowerShell required)", EnableHint: "scripts\\build.bat"},

		{ID: "crypto.none", Level: Core, Kind: "engine", Mandatory: false, Description: "Plaintext / no encryption step is a first-class choice"},
		{ID: "crypto.hmac_sha256", Level: Core, Kind: "engine", Mandatory: false, Description: "HMAC-SHA256 sign/verify"},
		{ID: "crypto.hmac_sha512", Level: Optional, Kind: "engine", Mandatory: false, Description: "HMAC-SHA512", EnableHint: "--alg hmac-sha512"},
		{ID: "crypto.hmac_sha1", Level: Optional, Kind: "engine", Mandatory: false, Description: "HMAC-SHA1 legacy", EnableHint: "--alg hmac-sha1 --allow-legacy"},
		{ID: "crypto.ed25519", Level: Optional, Kind: "engine", Mandatory: false, Description: "Ed25519 signatures", EnableHint: "--alg ed25519 --key"},
		{ID: "crypto.rsa_sha256", Level: Optional, Kind: "engine", Mandatory: false, Description: "RSA-SHA256 PEM sign/verify", EnableHint: "--alg rsa-sha256 --pem"},
		{ID: "crypto.aes_256_gcm", Level: Optional, Kind: "engine", Mandatory: false, Description: "AES-256-GCM body encryption", EnableHint: "pomra encrypt --alg aes-256-gcm"},

		{ID: "provider.generic", Level: Core, Kind: "provider", Mandatory: false, Description: "Generic HMAC — default dialect"},
		{ID: "provider.stripe", Level: Optional, Kind: "provider", Mandatory: false, Description: "Stripe-Signature helper", EnableHint: "--provider stripe"},
		{ID: "provider.paypal", Level: Optional, Kind: "provider", Mandatory: false, Description: "PayPal CRC32+RSA message builder/verify helpers", EnableHint: "--provider paypal"},
		{ID: "provider.standard_webhooks", Level: Optional, Kind: "provider", Mandatory: false, Description: "Standard Webhooks HMAC dialect", EnableHint: "--provider standard_webhooks"},
		{ID: "provider.binance_pay", Level: Optional, Kind: "provider", Mandatory: false, Description: "Binance Pay HMAC-SHA512 payload helpers", EnableHint: "--provider binance_pay"},
		{ID: "provider.zarinpal", Level: Optional, Kind: "provider", Mandatory: false, Description: "Zarinpal verify_api simulate + scenarios", EnableHint: "--scenario verify_api_ok|verify_api_skip"},
		{ID: "provider.idpay", Level: Optional, Kind: "provider", Mandatory: false, Description: "IDPay verify_api family scenarios", EnableHint: "--scenario verify_api_ok"},
		{ID: "provider.nextpay", Level: Optional, Kind: "provider", Mandatory: false, Description: "NextPay verify_api family scenarios", EnableHint: "--scenario verify_api_ok"},

		{ID: "export.json", Level: Core, Kind: "export", Mandatory: false, Description: "Canonical JSON report (default stdout)"},
		{ID: "export.sarif", Level: Optional, Kind: "export", Mandatory: false, Description: "SARIF 2.1.0 for AppSec CI", EnableHint: "--format sarif"},
		{ID: "export.html", Level: Optional, Kind: "export", Mandatory: false, Description: "Human HTML report", EnableHint: "--format html"},
		{ID: "export.compliance_card", Level: Optional, Kind: "export", Mandatory: false, Description: "One-page compliance summarize (text/md/json)", EnableHint: "pomra report summarize --file report.json"},
		{ID: "export.report_diff", Level: Optional, Kind: "export", Mandatory: false, Description: "Regression diff between two reports", EnableHint: "pomra diff --a baseline.json --b current.json"},
		{ID: "engine.suite", Level: Optional, Kind: "engine", Mandatory: false, Description: "Named multi-assertion suite file", EnableHint: "--suite-file examples/suites/ci-core.suite.json"},
		{ID: "engine.lock_lab_prod", Level: Optional, Kind: "engine", Mandatory: false, Description: "Safety locks: lab (permissive) vs prod (https, no weak/tls-insecure/private)", EnableHint: "--lock lab|prod"},

		{ID: "sdk.python", Level: Optional, Kind: "sdk", Mandatory: false, Description: "Assertion authoring", EnableHint: "pip install -e sdk/python"},
		{ID: "sdk.js", Level: Optional, Kind: "sdk", Mandatory: false, Description: "Assertion authoring", EnableHint: "sdk/js"},
		{ID: "locale.en", Level: Core, Kind: "locale", Mandatory: false, Description: "English CLI/docs"},
		{ID: "locale.fa", Level: Optional, Kind: "locale", Mandatory: false, Description: "Persian quickstart + --lang fa", EnableHint: "--lang fa"},
		{ID: "observe.log", Level: Optional, Kind: "export", Mandatory: false, Description: "Structured JSON logs to stderr/file", EnableHint: "--log --log-file"},
		{ID: "observe.alert", Level: Optional, Kind: "export", Mandatory: false, Description: "Webhook alert on FAIL", EnableHint: "--alert-webhook URL"},
		{ID: "observe.history", Level: Optional, Kind: "export", Mandatory: false, Description: "Append-only JSONL scan/demo history", EnableHint: "--history-file or POMRA_HISTORY_FILE"},
		{ID: "policy.net_lists", Level: Optional, Kind: "engine", Mandatory: false, Description: "Allow/deny/ignore host lists (whitelist/blacklist/ban/unlock)", EnableHint: "pomra policy … · --allow-host/--deny-host/--ignore-host"},
		{ID: "policy.url_scheme", Level: Optional, Kind: "engine", Mandatory: false, Description: "Lock live targets to any|https|http", EnableHint: "--url-scheme https · pomra policy set-scheme"},
		{ID: "policy.tls_client", Level: Optional, Kind: "engine", Mandatory: false, Description: "Optional TLS insecure / custom CA for live HTTP", EnableHint: "--tls-insecure · --tls-ca FILE"},
		{ID: "ux.explain", Level: Core, Kind: "engine", Mandatory: false, Description: "1s/3s plain-language explain"},
	}
}

func AssertNoneMandatory() bool {
	for _, c := range All() {
		if c.Mandatory {
			return false
		}
	}
	return true
}
