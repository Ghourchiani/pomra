# Crypto — signing & encryption (all optional)

Pomra treats **“no encryption”** as a valid choice. Many payment webhooks are HTTPS + HMAC only.  
Someone else’s stack may add RSA, Ed25519, or AES body envelopes — those paths are **opt-in**.

List live: `pomra crypto list`

## Mental model

| Layer | Question | Pomra |
|-------|----------|-------|
| Transport | TLS? | Your HTTPS — Pomra does not terminate TLS for you |
| Integrity | Signed? | Optional algs: HMAC / Ed25519 / RSA-SHA256 |
| Confidentiality | Encrypted body? | Optional: AES-256-GCM · or `none` |
| Dialect | Provider header shape? | `--provider generic\|stripe\|…` (unchanged) |

Integrity and confidentiality are **orthogonal**: you can sign plaintext, encrypt without signing, both, or neither.

## Algorithms (v0.1)

| ID | Kind | Notes |
|----|------|-------|
| `none` | none | Explicit plaintext / skip |
| `hmac-sha256` | sign | Default generic family |
| `hmac-sha512` | sign | Binance-style MAC family |
| `hmac-sha1` | sign | Legacy — requires `--allow-legacy` |
| `ed25519` | sign | `--key` 32-byte seed hex (or 64-byte private) |
| `rsa-sha256` | sign | `--pem` private (sign) or public/cert (verify) |
| `aes-256-gcm` | encrypt | `--key` 32 bytes or 64 hex; demos: `--allow-weak-key` |

Nothing is `mandatory: true` (enforced like the capability catalog).

## CLI

```bash
pomra crypto list

# Algorithm-first (any stack)
pomra sign   --alg hmac-sha256 --secret SEC --body '{"x":1}' --ts 1700000000
pomra verify --alg hmac-sha256 --secret SEC --body '{"x":1}' --ts 1700000000 --sig …
pomra sign   --alg ed25519 --key "$SEED_HEX" --body 'raw-message' --raw true
pomra sign   --alg rsa-sha256 --pem ./priv.pem --body 'message'
pomra verify --alg rsa-sha256 --pem ./pub.pem --body 'message' --sig …

# Encryption (optional)
pomra encrypt --alg aes-256-gcm --key "$KEY32HEX" --body '{"payment_ref":"p1"}'
pomra decrypt --alg aes-256-gcm --key "$KEY32HEX" --body "$ENVELOPE"
pomra encrypt --alg none --body '{"plain":true}'    # identity

# Provider dialects still work (no --alg)
pomra sign --provider generic --secret SEC --body '…'
```

## Honest limits

- Not a HSM / KMS / cert authority.
- PayPal/Binance **cert fetch** still integrator-supplied (see SUPPORT_MATRIX).
- AES key stretch (`--allow-weak-key`) is for **local demos only**.
- Custom proprietary ciphers: bring a witness that decrypts, or open an issue — we add algs as optional catalog entries, never as Core requirements.

## Scenarios

Webhook scans still default to provider HMAC dialects. Use `sign`/`encrypt` helpers to craft fixtures for exotic stacks, then point `--webhook-url` / witnesses at your SUT.
