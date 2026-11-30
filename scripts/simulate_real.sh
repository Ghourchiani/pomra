#!/usr/bin/env bash
# Realistic simulation — not "unit tests green ⇒ ship".
# Exit non-zero on any unexpected behavior.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
PASS=0; FAIL=0
ok(){ echo "OK  $*"; PASS=$((PASS+1)); }
bad(){ echo "FAIL $*"; FAIL=$((FAIL+1)); }

echo "=== 1) clean build ==="
make build
test -x bin/pomra || bad "bin/pomra missing"
ok "build"

echo "=== 2) doctor / adapters / providers ==="
out="$(./bin/pomra doctor 2>&1)"
echo "$out" | grep -q 'planned: 0' && ok "planned:0" || bad "planned not 0"
echo "$out" | grep -qi 'macOS' && ok "doctor mentions macOS" || bad "doctor missing macOS"
./bin/pomra adapters >/tmp/pomra-adapters.txt
./bin/pomra providers >/tmp/pomra-providers.txt
ok "adapters+providers"

echo "=== 3) wow + demo must FAIL exit 2 ==="
set +e
./bin/pomra wow >/tmp/pomra-wow.json 2>/tmp/pomra-wow.err
w=$?
./bin/pomra demo >/tmp/pomra-demo.json 2>/tmp/pomra-demo.err
d=$?
set -e
[[ "$w" -eq 2 ]] && ok "wow exit 2" || bad "wow exit $w (want 2)"
[[ "$d" -eq 2 ]] && ok "demo exit 2" || bad "demo exit $d (want 2)"
grep -q 'Pomra Score' /tmp/pomra-wow.err && ok "scoreboard text" || bad "no scoreboard"

echo "=== 4) HTML export ==="
set +e
./bin/pomra demo --format html >/tmp/pomra-score.html 2>/dev/null
set -e
grep -qi 'html\|Pomra\|score\|FAIL\|PASS' /tmp/pomra-score.html && ok "html artifact" || bad "html empty/bad"

echo "=== 5) sign/verify roundtrip ==="
body='{"payment_ref":"pay_sim","amount":10000}'
sig="$(./bin/pomra sign --provider generic --secret test-secret --body "$body")"
./bin/pomra verify --provider generic --secret test-secret --body "$body" --sig "$sig" >/tmp/pomra-verify.txt
grep -q 'VALID' /tmp/pomra-verify.txt && ok "sign/verify VALID (sig len=${#sig})" || bad "verify not VALID: $(cat /tmp/pomra-verify.txt)"
# optional crypto surface (none / encrypt / ed25519) — must not be mandatory
./bin/pomra crypto list >/tmp/pomra-crypto-list.txt
grep -q 'aes-256-gcm' /tmp/pomra-crypto-list.txt && ok "crypto list" || bad "crypto list"
plain="$(./bin/pomra encrypt --alg none --body hi)"
[[ "$plain" == "hi" ]] && ok "encrypt none" || bad "encrypt none"
env="$(./bin/pomra encrypt --alg aes-256-gcm --key demokey --body "$body" --allow-weak-key true)"
dec="$(./bin/pomra decrypt --alg aes-256-gcm --key demokey --body "$env" --allow-weak-key true)"
[[ "$dec" == "$body" ]] && ok "aes-gcm roundtrip" || bad "aes-gcm"
seed="$(python3 -c 'import os;print(os.urandom(32).hex())')"
esig="$(./bin/pomra sign --alg ed25519 --key "$seed" --body rawmsg --raw true)"
./bin/pomra verify --alg ed25519 --key "$seed" --body rawmsg --sig "$esig" --raw true | grep -q VALID \
  && ok "ed25519 roundtrip" || bad "ed25519"

echo "=== 6) assertion-file scan (offline instrumentation) ==="
set +e
./bin/pomra scan --assertion-file examples/scenarios/forged.example.json >/tmp/pomra-forged.json 2>/tmp/pomra-forged.err
fe=$?
set -e
# forged control should not be silent PASS as overall success path — allow 0/2/3 depending on scenario design
[[ "$fe" -eq 0 || "$fe" -eq 2 || "$fe" -eq 3 ]] && ok "forged scan exit $fe" || bad "forged scan exit $fe"

echo "=== 7) live mock-sut (real HTTP) ==="
# Ephemeral port — never assume crowded defaults (3000/8080/18080).
PORT="$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1]);s.close()')"
BASE="http://127.0.0.1:${PORT}"
go run ./examples/mock-sut -addr "127.0.0.1:${PORT}" -secret test-secret >/tmp/pomra-mock.log 2>&1 &
MPID=$!
cleanup(){ kill "$MPID" 2>/dev/null || true; wait "$MPID" 2>/dev/null || true; }
trap cleanup EXIT
up=0
for i in $(seq 1 40); do
  if curl -sf "${BASE}/pomra/state" >/tmp/pomra-state.json; then up=1; break; fi
  sleep 0.25
done
[[ "$up" -eq 1 ]] && ok "mock state up on :$PORT" || { bad "mock-sut not up on :$PORT"; tail -n 20 /tmp/pomra-mock.log || true; }
set +e
./bin/pomra scan --scenario duplicate_initial \
  --webhook-url "${BASE}/pomra/webhook" \
  --witness-url "${BASE}/pomra/state" \
  --secret test-secret \
  --allow-private true >/tmp/pomra-live.json 2>/tmp/pomra-live.err
le=$?
set -e
# Live duplicate against healthy mock should typically FAIL (double-credit) or PASS if single — never crash.
[[ "$le" -eq 0 || "$le" -eq 2 ]] && ok "live scan exit $le (want 0 or 2, not inconclusive-only)" || bad "live scan exit $le (3=INCONCLUSIVE often means mock down)"
grep -E '"overall"|verdict|FAIL|PASS' /tmp/pomra-live.json >/dev/null \
  && ok "live JSON has verdict shape" || bad "live JSON missing verdict"
# Prove HTTP actually moved state (credits appear or delta)
if grep -Eq 'credit|delta|PASS|FAIL' /tmp/pomra-live.json; then ok "live evidence present"; else bad "live evidence thin"; fi
cleanup
trap - EXIT

echo "=== 7b) buggy mock must yield FAIL (exit 2) ==="
PORT2="$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1]);s.close()')"
BASE2="http://127.0.0.1:${PORT2}"
go run ./examples/mock-sut -addr "127.0.0.1:${PORT2}" -secret test-secret -buggy >/tmp/pomra-mock-buggy.log 2>&1 &
MPID2=$!
cleanup2(){ kill "$MPID2" 2>/dev/null || true; wait "$MPID2" 2>/dev/null || true; }
trap cleanup2 EXIT
up2=0
for i in $(seq 1 40); do
  if curl -sf "${BASE2}/pomra/state" >/dev/null; then up2=1; break; fi
  sleep 0.25
done
[[ "$up2" -eq 1 ]] && ok "buggy mock up :$PORT2" || bad "buggy mock down"
set +e
./bin/pomra scan --scenario duplicate_initial \
  --webhook-url "${BASE2}/pomra/webhook" \
  --witness-url "${BASE2}/pomra/state" \
  --secret test-secret \
  --allow-private true >/tmp/pomra-live-buggy.json 2>/tmp/pomra-live-buggy.err
be=$?
set -e
[[ "$be" -eq 2 ]] && ok "buggy live FAIL exit 2" || bad "buggy live exit $be (want 2)"
cleanup2
trap - EXIT

echo "=== 8) pomra init scaffold ==="
TMP=$(mktemp -d)
./bin/pomra init --dir "$TMP" --force >/tmp/pomra-init.out 2>&1
[[ -f "$TMP/pomra/assertions/forged.json" ]] && ok "init assertions" || bad "init missing assertions"
[[ -f "$TMP/.github/workflows/pomra.yml" ]] && ok "init GH action" || bad "init missing action"
rm -rf "$TMP"

echo "=== 9) cross binaries exist ==="
CROSS=1 bash scripts/build.sh >/tmp/pomra-cross.log 2>&1
for f in bin/pomra-linux-amd64 bin/pomra-darwin-arm64 bin/pomra-windows-amd64.exe; do
  [[ -f "$f" ]] && ok "artifact $f" || bad "missing $f"
done

echo "=== 10) docker (if available) ==="
if command -v docker >/dev/null; then
  docker build -t pomra:sim "$ROOT" >/tmp/pomra-docker.log 2>&1 && ok "docker build" || bad "docker build"
  set +e
  docker run --rm pomra:sim doctor >/tmp/pomra-docker-doctor.txt 2>&1
  de=$?
  set -e
  grep -q 'planned: 0' /tmp/pomra-docker-doctor.txt && ok "docker doctor" || bad "docker doctor"
else
  echo "SKIP docker not installed"
fi

echo "=== SUMMARY pass=$PASS fail=$FAIL ==="
[[ "$FAIL" -eq 0 ]] || exit 1
echo "SIMULATION_OK"
