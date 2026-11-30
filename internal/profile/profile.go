package profile

import (
	"encoding/json"
	"fmt"
	"os"
)

// Profile selects an optional runtime shape. Missing file = Offline defaults.
// Profiles never pull Kafka/Redis/DB into Core.
type Profile struct {
	Name             string         `json:"name"`
	Mode             string         `json:"mode"` // offline | live
	WebhookURL       string         `json:"webhook_url,omitempty"`
	WitnessURL       string         `json:"witness_url,omitempty"`
	WitnessKind      string         `json:"witness_kind,omitempty"` // http_json | grpc
	StimulusKind     string         `json:"stimulus_kind,omitempty"` // webhook | api | kafka
	APIURL           string         `json:"api_url,omitempty"`
	APIMethod        string         `json:"api_method,omitempty"`
	KafkaPublishURL  string         `json:"kafka_publish_url,omitempty"`
	KafkaTopic       string         `json:"kafka_topic,omitempty"`
	Secret           string         `json:"secret,omitempty"`
	Provider         string         `json:"provider,omitempty"`
	Format           string         `json:"format,omitempty"`
	AssertFile       string         `json:"assertion_file,omitempty"`
	Scenario         string         `json:"scenario,omitempty"`
	UnixSocket       string         `json:"unix_socket,omitempty"` // optional UDS for live HTTP
	Notify           map[string]any `json:"notify,omitempty"` // optional log/alert block
}

func OfflineDefault() Profile {
	return Profile{Name: "offline", Mode: "offline", Provider: "generic", Format: "json"}
}

func LoadFile(path string) (Profile, error) {
	if path == "" {
		return OfflineDefault(), nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, fmt.Errorf("optional config %s: %w (omit --config to use offline defaults)", path, err)
	}
	p := OfflineDefault()
	if err := json.Unmarshal(raw, &p); err != nil {
		return Profile{}, err
	}
	if p.Mode == "" {
		p.Mode = "offline"
	}
	if p.Format == "" {
		p.Format = "json"
	}
	if p.Provider == "" {
		p.Provider = "generic"
	}
	if p.Name == "" {
		p.Name = "custom"
	}
	return p, nil
}

func MergeFlags(p Profile, flags map[string]string) Profile {
	if v := flags["webhook-url"]; v != "" {
		p.WebhookURL = v
		p.Mode = "live"
	}
	if v := flags["witness-url"]; v != "" {
		p.WitnessURL = v
		p.Mode = "live"
	}
	if v := flags["secret"]; v != "" {
		p.Secret = v
	}
	if v := flags["provider"]; v != "" {
		p.Provider = v
	}
	if v := flags["format"]; v != "" {
		p.Format = v
	}
	if v := flags["assertion-file"]; v != "" {
		p.AssertFile = v
	}
	if v := flags["scenario"]; v != "" {
		p.Scenario = v
	}
	if v := flags["witness"]; v != "" {
		p.WitnessKind = v
	}
	if v := flags["stimulus"]; v != "" {
		p.StimulusKind = v
	}
	if v := flags["api-url"]; v != "" {
		p.APIURL = v
		p.Mode = "live"
	}
	if v := flags["api-method"]; v != "" {
		p.APIMethod = v
	}
	if v := flags["kafka-publish-url"]; v != "" {
		p.KafkaPublishURL = v
		p.Mode = "live"
	}
	if v := flags["kafka-topic"]; v != "" {
		p.KafkaTopic = v
	}
	if v := flags["unix-socket"]; v != "" && v != "true" {
		p.UnixSocket = v
	}
	if v := flags["profile"]; v != "" {
		p.Name = v
		if v == "offline" {
			p.Mode = "offline"
		}
		if v == "live" {
			p.Mode = "live"
		}
	}
	return p
}

func (p Profile) ValidateLive() error {
	if p.Mode != "live" {
		return nil
	}
	if p.WitnessURL == "" {
		return fmt.Errorf("live profile needs witness_url")
	}
	kind := p.StimulusKind
	if kind == "" {
		kind = "webhook"
	}
	switch kind {
	case "webhook":
		if p.WebhookURL == "" || p.Secret == "" {
			return fmt.Errorf("live webhook stimulus needs webhook_url + secret")
		}
	case "api":
		if p.APIURL == "" && p.WebhookURL == "" {
			return fmt.Errorf("live api stimulus needs api_url (or webhook_url as target)")
		}
	case "kafka":
		if p.KafkaPublishURL == "" {
			return fmt.Errorf("live kafka stimulus needs kafka_publish_url")
		}
	default:
		return fmt.Errorf("unknown stimulus_kind %q (webhook|api|kafka)", kind)
	}
	return nil
}
