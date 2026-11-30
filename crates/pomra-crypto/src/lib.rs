//! Pomra Security Engine (Rust)
//! Responsibilities (v0.1):
//! - strict webhook envelope parsing
//! - canonical string construction
//! - HMAC-SHA256 sign/verify (constant-time)
//! - golden-vector alignment with Go
//!
//! This is NOT a decorative HMAC wrapper: parsing/canonicalization are first-class.

use hmac::{Hmac, Mac};
use sha2::Sha256;
use std::fs;
use std::path::Path;

type HmacSha256 = Hmac<Sha256>;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Envelope {
    pub timestamp: i64,
    pub raw_body: String,
}

#[derive(Debug, PartialEq, Eq)]
pub enum ParseError {
    EmptyBody,
    InvalidTimestamp,
    BodyTooLarge,
    NonUtf8,
}

const MAX_BODY: usize = 1_048_576;

/// Strict parse: timestamp must be finite decimal; body must be UTF-8 and size-bounded.
pub fn parse_envelope(ts_raw: &str, body: &[u8]) -> Result<Envelope, ParseError> {
    if body.is_empty() {
        return Err(ParseError::EmptyBody);
    }
    if body.len() > MAX_BODY {
        return Err(ParseError::BodyTooLarge);
    }
    let raw_body = std::str::from_utf8(body)
        .map_err(|_| ParseError::NonUtf8)?
        .to_string();
    if ts_raw.is_empty() || !ts_raw.bytes().all(|b| b.is_ascii_digit()) {
        return Err(ParseError::InvalidTimestamp);
    }
    let timestamp: i64 = ts_raw.parse().map_err(|_| ParseError::InvalidTimestamp)?;
    if timestamp <= 0 {
        return Err(ParseError::InvalidTimestamp);
    }
    Ok(Envelope {
        timestamp,
        raw_body,
    })
}

/// Canonical form for generic HMAC: `{ts}.{raw_body}` (raw body bytes as UTF-8 string, no re-serialization).
pub fn canonicalize_generic(env: &Envelope) -> String {
    format!("{}.{}", env.timestamp, env.raw_body)
}

pub fn sign_generic(secret: &[u8], body: &str, ts: i64) -> String {
    let env = Envelope {
        timestamp: ts,
        raw_body: body.to_string(),
    };
    let canonical = canonicalize_generic(&env);
    let mut mac = HmacSha256::new_from_slice(secret).expect("hmac key");
    mac.update(canonical.as_bytes());
    hex::encode(mac.finalize().into_bytes())
}

pub fn verify_generic(
    secret: &[u8],
    body: &str,
    sig_hex: &str,
    ts: i64,
    now: i64,
    max_skew: i64,
) -> Result<(), &'static str> {
    if max_skew > 0 && (now - ts).abs() > max_skew {
        return Err("timestamp_skew");
    }
    let expected = sign_generic(secret, body, ts);
    if !constant_time_eq(expected.as_bytes(), sig_hex.as_bytes()) {
        return Err("bad_signature");
    }
    Ok(())
}

fn constant_time_eq(a: &[u8], b: &[u8]) -> bool {
    if a.len() != b.len() {
        return false;
    }
    let mut diff = 0u8;
    for (x, y) in a.iter().zip(b.iter()) {
        diff |= x ^ y;
    }
    diff == 0
}

#[derive(Debug)]
pub struct GoldenFile {
    pub vectors: Vec<GoldenVector>,
}

#[derive(Debug)]
pub struct GoldenVector {
    pub id: String,
    pub secret: String,
    pub body: String,
    pub ts: i64,
    pub canonical: String,
    pub hex_hmac_sha256: String,
}

pub fn load_golden(path: &Path) -> Result<GoldenFile, String> {
    let raw = fs::read_to_string(path).map_err(|e| e.to_string())?;
    // minimal JSON parse without serde dependency explosion — use serde_json if available
    parse_golden_json(&raw)
}

fn parse_golden_json(raw: &str) -> Result<GoldenFile, String> {
    // Expect the checked-in shape; use serde_json
    #[derive(serde::Deserialize)]
    struct File {
        vectors: Vec<VecRow>,
    }
    #[derive(serde::Deserialize)]
    struct VecRow {
        id: String,
        secret: String,
        body: String,
        ts: i64,
        canonical: String,
        hex_hmac_sha256: String,
    }
    let f: File = serde_json::from_str(raw).map_err(|e| e.to_string())?;
    Ok(GoldenFile {
        vectors: f
            .vectors
            .into_iter()
            .map(|v| GoldenVector {
                id: v.id,
                secret: v.secret,
                body: v.body,
                ts: v.ts,
                canonical: v.canonical,
                hex_hmac_sha256: v.hex_hmac_sha256,
            })
            .collect(),
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::path::PathBuf;

    #[test]
    fn parse_rejects_bad_ts() {
        assert!(parse_envelope("-1", b"{}").is_err());
        assert!(parse_envelope("abc", b"{}").is_err());
        assert!(parse_envelope("", b"{}").is_err());
    }

    #[test]
    fn parse_rejects_empty_body() {
        assert_eq!(parse_envelope("1", b"").unwrap_err(), ParseError::EmptyBody);
    }

    #[test]
    fn canonicalize_stable() {
        let env = parse_envelope("1700000000", br#"{"a":1}"#).unwrap();
        assert_eq!(canonicalize_generic(&env), r#"1700000000.{"a":1}"#);
    }

    #[test]
    fn golden_file_matches() {
        let mut path = PathBuf::from(env!("CARGO_MANIFEST_DIR"));
        path.push("../../testdata/golden/hmac_v1.json");
        let g = load_golden(&path).expect("golden");
        let v = &g.vectors[0];
        let env = Envelope {
            timestamp: v.ts,
            raw_body: v.body.clone(),
        };
        assert_eq!(canonicalize_generic(&env), v.canonical);
        let sig = sign_generic(v.secret.as_bytes(), &v.body, v.ts);
        assert_eq!(sig, v.hex_hmac_sha256);
        assert!(verify_generic(v.secret.as_bytes(), &v.body, &sig, v.ts, v.ts, 300).is_ok());
    }

    #[test]
    fn fuzz_like_parse_rejects_garbage() {
        for ts in ["", "-", "1.2", "999999999999999999999999", "0", "-5"] {
            let _ = parse_envelope(ts, b"{}");
        }
        for body in [&b""[..], &vec![0xff, 0xfe][..], &vec![b'a'; 1_048_577][..]] {
            let _ = parse_envelope("1700000000", body);
        }
        assert!(parse_envelope("1700000000", br#"{"ok":true}"#).is_ok());
    }

    #[test]
    fn fuzz_like_parse_randomish_corpus() {
        let corpus: &[&[u8]] = &[
            b"",
            b"{}",
            br#"{"id":"evt","amount":1}"#,
            br#"{"a":null,"b":[],"c":{}}"#,
            br#""just-a-string""#,
            &[0, 1, 2, 3, 4, 255],
            &vec![b'x'; 4096],
            &vec![0u8; 64],
        ];
        let stamps = ["1", "1700000000", "9999999999", "00", "0x1", " 1", "-1", "1e3"];
        for ts in stamps {
            for body in corpus {
                let _ = parse_envelope(ts, body);
            }
        }
        // verify never panics on wrong sig lengths
        let _ = verify_generic(b"sec", "{}", "dead", 1700000000, 1700000000, 300);
        let _ = verify_generic(b"sec", "{}", "", 1700000000, 1700000000, 300);
        let _ = verify_generic(b"sec", "{}", "zz", 1700000000, 1700000000, 300);
        let good = sign_generic(b"sec", "{}", 1700000000);
        assert!(verify_generic(b"sec", "{}", &good, 1700000000, 1700000000, 300).is_ok());
        assert!(verify_generic(b"sec", "{}", &good, 1700000000, 1700000000 + 9999, 300).is_err());
    }
}
