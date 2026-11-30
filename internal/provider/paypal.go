package provider

import (
	"hash/crc32"
	"strconv"
)

// PayPal webhook helpers — OPTIONAL.
// Full RSA-SHA256 verify needs the PEM from paypal-cert-url (integrator supplies).
// Here we expose the canonical message string builders used by PayPal self-verification:
//
//	transmissionId|timeStamp|webhookId|crc32(rawBody)
//
// so tests/scenarios can forge/tamper deliberately without embedding PayPal infra.

func PayPalCRC32(rawBody []byte) uint32 {
	return crc32.ChecksumIEEE(rawBody)
}

func PayPalSignedMessage(transmissionID, transmissionTime, webhookID string, rawBody []byte) string {
	crc := PayPalCRC32(rawBody)
	return transmissionID + "|" + transmissionTime + "|" + webhookID + "|" + strconv.FormatUint(uint64(crc), 10)
}

// PayPalHeaders lists the header names integrators must preserve (documentation aid).
func PayPalHeaders() []string {
	return []string{
		"paypal-transmission-id",
		"paypal-transmission-time",
		"paypal-transmission-sig",
		"paypal-cert-url",
		"paypal-auth-algo",
	}
}
