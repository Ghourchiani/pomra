# Preflight audit — before first public upload

Written for Pomra + lessons from OSS communities, businesses, and security news.  
Companion: [`UPLOAD_GUIDE.md`](UPLOAD_GUIDE.md) · [`RELEASE.md`](RELEASE.md).

---

## 1. Your fear is validated by the industry

Deleting a public repo / making it private / force-pushing after a bad release **does not erase the past**:

| Source | Lesson |
|--------|--------|
| [Truffle Security — CFOR](https://trufflesecurity.com/blog/anyone-can-access-deleted-and-private-repo-data-github) · [The Register](https://www.theregister.com/security/2024/07/25/data_from_deleted_github_repos_may_not_really_be_deleted/) | Deleted upstream can still be reachable via **forks + commit SHA** |
| [TechCrunch / Lasso 2025](https://techcrunch.com/2025/02/26/thousands-of-exposed-github-repositories-now-private-can-still-be-accessed-through-copilot/) | Once-public repos (even briefly) can linger in **search/AI caches** (~20k repos studied) |
| [GitHub docs — secret leakage](https://docs.github.com/en/code-security/concepts/secret-security/secret-leakage-risks) | Secrets in history stay after you delete the file; bots scan new public repos in **minutes** |
| [Sandbox99 publish checklist](https://sandbox99.cc/before-you-hit-publish-the-security-checklist-for-taking-your-github-repository-public/) | Sweep **all history**, rotate first, rewrite second — never “upload then clean” |

So the old habit (ship → see shame → delete) is the **highest-risk** pattern. Fix **before** first public byte.

---

## 2. What communities say about “not ready”

| Voice | Takeaway for Pomra |
|-------|-------------------|
| StackExchange / OSS Reddit | Ship early **if labeled honestly** (alpha/v0.1, known gaps). Silence kills more projects than bugs. |
| “Ruined launch” stories | Damage = confusing first 60s + overclaim, not missing adapter #12. |
| Business shipping essays | Trust breaks when version spam + broken promises; one clear v0.1 + STATUS honesty wins. |
| Research-software culture | Reputation = **how fast you fix**, not “zero bugs forever.” |

Pomra already has the right shield: intentional FAIL, SUPPORT_MATRIX “no”, BRAND_VOICE, `planned: 0`. Use them; don’t hide behind more features.

---

## 3. Common first-upload mistakes (generic)

1. **Push dirty git history** (old names, `.env`, keys, “tmp hack”).  
2. **Assume delete/private fixes leaks** (forks + caches disagree).  
3. **Module path ≠ GitHub path** (`go install` breaks on day one).  
4. **README promises Complete / partnership / SLA** you don’t have.  
5. **Binary or `node_modules` / `.venv` / huge media dumps** in git.  
6. **Release tag before CI green** → yank Release → look unreliable.  
7. **Hire/investor story mixed into product README** (wrong audience).  
8. **npm name squat without owning the CLI story** (confusion + supply-chain risk).  
9. **Real customer PII / staging hostnames** in fixtures.  
10. **Many micro-releases in 48h** (“shipped 21 versions, broke trust”).

---

## 4. Pomra-specific findings (this machine)

| Risk | Status | Action before push |
|------|--------|--------------------|
| Git has **1 commit** still full of **PayTruth** paths (`cmd/paytruth`, old README) | **HIGH** | Do **orphan / squash to one clean Pomra commit** — do not push current `43dc852` history |
| `go.mod` → `github.com/BTF-Kabir-2020/pomra` | **FIXED** | Locked to personal GitHub account path |
| Real secrets in tree | **OK** (no `.env`; only fixture `whsec_…test…` in tests) | Keep fixtures fake; never paste live PSP keys |
| `bin/`, `.venv`, `target/` | **OK** (gitignored) | Double-check `git status` before push |
| Media ~69MB | **OK-ish** | Prefer Git LFS later if growing; current MP4s are small |
| `docs/launch/*` hiring / trending kits | **MEDIUM** | Fine as private notes; **don’t link from README** on day 1 (conflicts with BRAND_VOICE “no hiring funnel”) |
| Amen named in old DECISIONS channel list | **fixed** | Removed employer channel from SUPPORT decision line |
| Overclaim PSP Complete | **OK** if SUPPORT_MATRIX stays linked | Never soft-delete honesty rows for launch hype |
| `gh` not logged in here | **ops** | Auth on your machine for create/push |

---

## 5. Mandatory sequence (error-minimizing)

```text
1) Decide GitHub path (BTF-Kabir-2020/pomra  XOR  pomra-cli/pomra) → sync go.mod
2) Orphan clean tree (no PayTruth commit on remote)
3) git status — zero secrets, zero bin/, zero .venv
4) make test && wow exit 2 && doctor planned:0
5) Private repo first (optional 24h soak) OR public with v0.1.0-alpha.1
6) Social preview upload BEFORE first big share
7) One Release only when Actions green
8) One announcement post — not five channels in one hour
9) Patch bugs in v0.1.1 — do not delete the repo
```

Orphan recipe (local, no remote yet):

```bash
cd /root/pomra
# after go.mod path is final:
git checkout --orphan public-v0
git add -A
git status   # review every path
git commit -m "release: Pomra 0.1.0"
# later: git branch -M master && git remote add origin … && git push -u origin master
```

---

## 6. What “bug after release” should look like (healthy)

- Issue opened → fix → tag `v0.1.1`  
- Changelog line honest (“fixed X”)  
- **Never** delete Release / repo to hide shame  

That is what communities and employers actually respect.
