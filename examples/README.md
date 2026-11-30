# Examples

| Path | What |
|------|------|
| `mock-sut/` | Tiny Go webhook + witness for live demos (`make mock-sut`) |
| `scenarios/*.json` | Assertion files for `--assertion-file` |
| `config/full.optional.json` | Optional profile + notify block |
| `node-express/witness-handler.js` | Express witness sketch |
| `wordpress/pomra-witness.php` | WP REST witness sketch |
| `github-action/pomra.yml` | CI workflow uploading HTML score |
| `handlers/` | Extra handler sketches (if present) |

Quick:
```bash
make mock-sut &
make live-demo
```
