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
- [ ] Confirm binaries + `SHA256SUMS.txt` on the Release page
- [ ] Confirm GHCR: `docker pull ghcr.io/ghourchiani/pomra:0.1.0` (org Packages; legacy mirror `btf-kabir-2020` OK)
- [ ] Social preview: `docs/media/social/github-social.jpg`
- [ ] Wiki: leave thin (Home → README) or disable — do **not** duplicate `docs/`
- [ ] Post from `docs/media/COPY_PACK.md` when ready

## 4. Explicitly later (not v0.1 blockers)
| Channel | Why wait |
|---------|----------|
| npm / PyPI / crates.io | Authoring/engine only — CLI ships as binary + GHCR |
| Homebrew / Scoop | After first binary Release has users |
| Fat Wiki | Docs stay in-repo so they version with code |

## 5. Rollback
Delete the GitHub Release + tag if a bad build ships; never force-push `master` without agreement.
