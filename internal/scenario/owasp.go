package scenario

import "github.com/BTF-Kabir-2020/pomra/internal/evidence"

// OWASP Webhook Security Cheat Sheet inspired helpers — OPTIONAL presets.
// Same Evidence/Verdict engine; no new infra.

// MissingSignatureExpectReject: forged/empty sig must not credit.
func MissingSignatureExpectReject(sub evidence.Subject) Assertion {
	return Forged(sub, false)
}

// SkewReplayExpectNoExtraCredit: replay after success → delta 0.
func SkewReplayExpectNoExtraCredit(sub evidence.Subject) Assertion {
	return ReplayAfterSuccess(sub)
}

// ConcurrentIdempotency: N workers → exactly one credit.
func ConcurrentIdempotency(sub evidence.Subject) Assertion {
	return Concurrent(sub, false)
}

// AmountIntegrity: tampered amount must not create matching authoritative credit.
func AmountIntegrity(sub evidence.Subject) Assertion {
	return AmountTamper(sub, false)
}
