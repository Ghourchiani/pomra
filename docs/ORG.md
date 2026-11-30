# What organizations usually need (and how Pomra covers it)

Pomra stays a **local CLI**. No SaaS dashboard. Org value = evidence, repeatability, CI, and honest limits.

## Compliance one-pager

```bash
pomra demo --format json > /tmp/demo.json   # exit 2 expected (intentional FAIL in suite)
pomra report summarize --file /tmp/demo.json --format text
pomra report summarize --file /tmp/demo.json --format md > card.md
pomra report summarize --file /tmp/demo.json --format json
```

## Regression diff

```bash
pomra scan --suite-file examples/suites/ci-core.suite.json --format json > current.json
pomra diff --a baseline.json --b current.json
# exit 2 if new FAIL (regressed)
```

## Named suites (QA)

```bash
pomra scan --suite-file examples/suites/ci-core.suite.json
```

Schema: `pomra.suite.v0.1` — inline `assertions` and/or `files` refs.

## Locks: lab vs prod

| Lock | Effect |
|------|--------|
| `--lock lab` | allow-private default on; scheme any — local/docker |
| `--lock prod` | forces `https`; forbids `--tls-insecure`, `--allow-weak-secret`, `--allow-private` |

```bash
pomra scan --lock prod --scenario forged --webhook-url https://… --witness-url https://… --secret …
```

Presets: `examples/config/lab.json` · `examples/config/prod.json`.

## CI templates

- GitHub: `pomra init` → `.github/workflows/pomra.yml`
- GitLab: `examples/ci/gitlab-ci.yml`
- Jenkins: `examples/ci/Jenkinsfile`

## PSP fixtures (optional, not Complete)

`examples/fixtures/{generic,stripe,zarinpal}/` — helpers only. See [`SUPPORT_MATRIX.md`](SUPPORT_MATRIX.md).

## Still external (not this doc)

Public GitHub upload, Social preview, live ghourchiani paste — human release steps in [`UPLOAD_GUIDE.md`](UPLOAD_GUIDE.md).
