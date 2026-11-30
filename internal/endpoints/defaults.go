// Package endpoints — documented default listen/path hints for labs.
// Nothing here is mandatory: every live URL/path/socket is caller-owned.
package endpoints

// Lab defaults intentionally avoid crowded ports (3000, 8080, 8000, 5000, 18080, …).
const (
	DefaultMockHost = "127.0.0.1"
	DefaultMockPort = "17913"
	DefaultMockAddr = "127.0.0.1:17913"

	DefaultWebhookPath = "/pomra/webhook"
	DefaultStatePath   = "/pomra/state"
	DefaultAPIPath     = "/pomra/api"

	// Env keys (optional convenience — flags win)
	EnvWebhookURL      = "POMRA_WEBHOOK_URL"
	EnvWitnessURL      = "POMRA_WITNESS_URL"
	EnvAPIURL          = "POMRA_API_URL"
	EnvKafkaPublishURL = "POMRA_KAFKA_PUBLISH_URL"
	EnvKafkaTopic      = "POMRA_KAFKA_TOPIC"
	EnvSecret          = "POMRA_SECRET"
	EnvUnixSocket      = "POMRA_UNIX_SOCKET"
	EnvAllowPrivate    = "POMRA_ALLOW_PRIVATE"
	EnvPolicyFile      = "POMRA_POLICY_FILE"
	EnvHistoryFile     = "POMRA_HISTORY_FILE"
	EnvMockAddr        = "POMRA_MOCK_ADDR"
)

// MockBaseURL builds http://host:port for docs/examples.
func MockBaseURL() string {
	return "http://" + DefaultMockAddr
}
