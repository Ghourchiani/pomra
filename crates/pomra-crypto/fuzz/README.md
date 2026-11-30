# Fuzz scaffold (optional nightly)

Unit tests `fuzz_like_*` in `src/lib.rs` always run on stable (`cargo test`).

`cargo-fuzz` needs nightly — optional, never required for release:

```bash
cargo install cargo-fuzz
cargo +nightly fuzz run parse_envelope
```

Target: `fuzz_targets/parse_envelope.rs` · package: this `Cargo.toml`.
