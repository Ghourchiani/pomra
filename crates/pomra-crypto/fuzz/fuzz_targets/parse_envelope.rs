#![no_main]
use libfuzzer_sys::fuzz_target;
use pomra_crypto::parse_envelope;

fuzz_target!(|data: &[u8]| {
    if data.len() < 2 {
        return;
    }
    let split = (data[0] as usize) % (data.len().saturating_sub(1).max(1));
    let ts = std::str::from_utf8(&data[1..1 + split]).unwrap_or("");
    let body = &data[1 + split..];
    let _ = parse_envelope(ts, body);
});
