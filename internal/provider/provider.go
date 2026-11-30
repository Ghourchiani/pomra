package provider

import (
	"fmt"
	"strings"
	"time"
)

// Kind classifies how truth is established for a provider family.
type Kind string

const (
	KindSignedWebhook Kind = "signed_webhook"
	KindVerifyAPI     Kind = "verify_api"
)

type Provider struct {
	ID          string
	DisplayName string
	Kind        Kind
	DocURL      string
}

var registry = map[string]Provider{
	"generic": {
		ID: "generic", DisplayName: "Generic HMAC (default)", Kind: KindSignedWebhook,
		DocURL: "https://github.com/BTF-Kabir-2020/pomra",
	},
	"stripe": {
		ID: "stripe", DisplayName: "Stripe-Signature (optional)", Kind: KindSignedWebhook,
		DocURL: "https://stripe.com/docs/webhooks",
	},
	"standard_webhooks": {
		ID: "standard_webhooks", DisplayName: "Standard Webhooks (optional)", Kind: KindSignedWebhook,
		DocURL: "https://www.standardwebhooks.com/",
	},
	"paypal": {
		ID: "paypal", DisplayName: "PayPal CRC helpers (optional; RSA by integrator)", Kind: KindSignedWebhook,
		DocURL: "https://developer.paypal.com/api/rest/webhooks/",
	},
	"binance_pay": {
		ID: "binance_pay", DisplayName: "Binance Pay HMAC-SHA512 payload (optional; RSA webhook by integrator)", Kind: KindSignedWebhook,
		DocURL: "https://developers.binance.com/docs/binance-pay/api-common",
	},
	"zarinpal": {
		ID: "zarinpal", DisplayName: "Zarinpal verify_api scenarios (optional)", Kind: KindVerifyAPI,
		DocURL: "https://www.zarinpal.com/docs",
	},
	"idpay": {
		ID: "idpay", DisplayName: "IDPay verify_api scenarios (optional)", Kind: KindVerifyAPI,
		DocURL: "https://idpay.ir/web-service/v1.1/",
	},
	"nextpay": {
		ID: "nextpay", DisplayName: "NextPay verify_api scenarios (optional)", Kind: KindVerifyAPI,
		DocURL: "https://nextpay.org/nx/docs",
	},
}

func Get(id string) (Provider, error) {
	p, ok := registry[strings.ToLower(strings.TrimSpace(id))]
	if !ok {
		return Provider{}, fmt.Errorf("unknown provider %q (try: pomra providers)", id)
	}
	return p, nil
}

func List() []Provider {
	order := []string{"generic", "stripe", "standard_webhooks", "paypal", "binance_pay", "zarinpal", "idpay", "nextpay"}
	out := make([]Provider, 0, len(order))
	for _, id := range order {
		out = append(out, registry[id])
	}
	return out
}

type Event struct {
	ID       string            `json:"id"`
	Type     string            `json:"type"`
	Amount   int64             `json:"amount"`
	Currency string            `json:"currency"`
	Created  int64             `json:"created"`
	Extra    map[string]string `json:"extra,omitempty"`
}

func NewEvent(id, typ string, amount int64, currency string) Event {
	return Event{
		ID: id, Type: typ, Amount: amount, Currency: currency,
		Created: time.Now().Unix(), Extra: map[string]string{},
	}
}
