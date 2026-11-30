# CI drop-ins (optional)

| File | Use |
|------|-----|
| `../.github` via `pomra init` | GitHub Actions |
| `gitlab-ci.yml` | GitLab CI |
| `Jenkinsfile` | Jenkins |

Typical gate:

```bash
pomra scan --suite-file examples/suites/ci-core.suite.json --format json > report.json
pomra report summarize --file report.json --format md > card.md
pomra diff --a baseline.json --b report.json   # exit 2 on regression
```

Locks: `--lock lab` (local/docker) · `--lock prod` (https only, no weak/tls-insecure/private).
