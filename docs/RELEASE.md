# Pomra release checklist (v0.1+)

**Human step-by-step (FA):** [`UPLOAD_GUIDE.md`](UPLOAD_GUIDE.md)

Ship the **CLI binary** first. Do **not** block on npm/PyPI/Homebrew.

## 0. Preflight (local)
```bash
make test && make build
make rest-test                          # OpenAPI + mock-sut HTTP
make sim                                # realistic gate (required before upload)
./bin/pomra doctor | grep 'planned: 0'
./bin/pomra wow; test $? -eq 2
CROSS=1 bash scripts/build.sh
python3 scripts/render_launch_pack.py   # if media changed
```

## 1. GitHub repo (once)
1. Create public repo `BTF-Kabir-2020/pomra` (matches `go.mod`). Do **not** push `backup/paytruth-history`.
2. Push `master` / tag later.
3. **Settings → General → Social preview** → upload `docs/media/social/github-social.jpg` (1280×640).
4. About: paste description from `docs/media/COPY_PACK.md` §C · topics: `payment-security` `webhooks` `cli` `golang` `oss`.
5. Enable Issues · Discussions optional.

## 2. Tag release
```bash
git tag -a v0.1.0 -m "Pomra 0.1.0"
git push origin v0.1.0
```
`.github/workflows/release.yml` builds linux/windows/darwin amd64+arm64, uploads artifacts + SHA256SUMS, creates the GitHub Release.

## 3. After Release UI is green
- [ ] Attach or confirm binaries on the Release page
- [ ] Pin README blurb + before-after image
- [ ] Optional: GHCR / Docker Hub (`docker build -t pomra:0.1.0 .`)
- [ ] Post from `docs/media/COPY_PACK.md` (X · Bluesky · TG · …)
- [ ] Later: copy `docs/site-drafts/` → ghourchiani.ir (see `docs/media/GHOURCHIANI_SITE.md`)

## 4. Explicitly later (not v0.1 blockers)
| Channel | Why wait |
|---------|----------|
| npm `@pomra/authoring` | Authoring SDK only — CLI is the product |
| PyPI `pomra` | Same |
| crates.io `pomra-crypto` | Internal engine |
| Homebrew / Scoop | After first binary Release has users |

## 5. Rollback
Delete the GitHub Release + tag if a bad build ships; never force-push `master` without agreement.
