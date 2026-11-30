#!/usr/bin/env bash
# REST contract tests against examples/mock-sut (curl — no Postman GUI required).
# Also validates OpenAPI file exists. Optional: newman if installed.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
PASS=0; FAIL=0
ok(){ echo "OK  $*"; PASS=$((PASS+1)); }
bad(){ echo "FAIL $*"; FAIL=$((FAIL+1)); }

OPENAPI="$ROOT/docs/openapi/pomra-http.v0.1.yaml"
COLL="$ROOT/docs/postman/Pomra.mock-sut.postman_collection.json"
[[ -f "$OPENAPI" ]] && ok "openapi present" || bad "missing openapi"
[[ -f "$COLL" ]] && ok "postman collection present" || bad "missing postman"
# minimal YAML sanity
grep -q 'openapi: 3' "$OPENAPI" && ok "openapi 3.x" || bad "openapi header"
grep -q '/pomra/webhook' "$OPENAPI" && grep -q '/pomra/state' "$OPENAPI" && ok "paths webhook+state" || bad "openapi paths"

PORT="$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1]);s.close()')"
BASE="http://127.0.0.1:${PORT}"
SECRET=test-secret
REF="pay_rest_$(date +%s)"

go run ./examples/mock-sut -addr "127.0.0.1:${PORT}" -secret "$SECRET" >/tmp/pomra-rest-mock.log 2>&1 &
MPID=$!
cleanup(){ kill "$MPID" 2>/dev/null || true; wait "$MPID" 2>/dev/null || true; }
trap cleanup EXIT

up=0
for i in $(seq 1 40); do
  if curl -sf "$BASE/pomra/state" >/dev/null; then up=1; break; fi
  sleep 0.25
done
[[ "$up" -eq 1 ]] && ok "mock up :$PORT" || bad "mock down"

# empty witness
code=$(curl -s -o /tmp/pomra-rest-state0.json -w '%{http_code}' "$BASE/pomra/state?payment_ref=$REF")
[[ "$code" == "200" ]] && ok "GET /pomra/state 200" || bad "GET /pomra/state $code"
python3 - <<PY
import json
j=json.load(open("/tmp/pomra-rest-state0.json"))
assert "credits" in j and "payment_status" in j and "processing_complete" in j
print("shape ok")
PY
ok "witness JSON shape"

# signed webhook
BODY=$(printf '{"payment_ref":"%s","amount":10000,"currency":"IRR"}' "$REF")
TS=$(date +%s)
MSG="${TS}.${BODY}"
SIG=$(MSG="$MSG" SECRET="$SECRET" python3 -c 'import hmac,hashlib,os;print(hmac.new(os.environ["SECRET"].encode(),os.environ["MSG"].encode(),hashlib.sha256).hexdigest())')
code=$(curl -s -o /tmp/pomra-rest-wh.txt -w '%{http_code}' \
  -X POST "$BASE/pomra/webhook" \
  -H "Content-Type: application/json" \
  -H "X-Timestamp: $TS" \
  -H "X-Signature: $SIG" \
  --data "$BODY")
[[ "$code" == "200" ]] && ok "POST /pomra/webhook signed 200" || bad "POST /pomra/webhook $code $(cat /tmp/pomra-rest-wh.txt)"

code=$(curl -s -o /tmp/pomra-rest-state1.json -w '%{http_code}' "$BASE/pomra/state?payment_ref=$REF")
python3 - <<PY
import json
j=json.load(open("/tmp/pomra-rest-state1.json"))
assert j["payment_status"] in ("credited","paid","success"), j
assert len(j["credits"])>=1
print("credited ok")
PY
ok "witness after credit"

# bad sig
code=$(curl -s -o /tmp/pomra-rest-bad.txt -w '%{http_code}' \
  -X POST "$BASE/pomra/webhook" \
  -H "Content-Type: application/json" \
  -H "X-Timestamp: $TS" \
  -H "X-Signature: deadbeef" \
  --data '{"payment_ref":"x","amount":1}')
[[ "$code" == "401" ]] && ok "bad sig → 401" || bad "bad sig got $code"

# optional newman
if command -v newman >/dev/null; then
  # rewrite env baseUrl for free port
  ENV=/tmp/pomra-newman-env.json
  python3 - <<PY
import json
env=json.load(open("$ROOT/docs/postman/Pomra.local.postman_environment.json"))
for v in env["values"]:
  if v["key"]=="baseUrl":
    v["value"]="$BASE"
json.dump(env, open("$ENV","w"))
PY
  newman run "$COLL" -e "$ENV" --reporters cli >/tmp/pomra-newman.log 2>&1 \
    && ok "newman collection" || { bad "newman"; tail -n 20 /tmp/pomra-newman.log; }
else
  echo "SKIP newman not installed (optional)"
fi

echo "=== REST SUMMARY pass=$PASS fail=$FAIL ==="
[[ "$FAIL" -eq 0 ]] || exit 1
echo "REST_CONTRACT_OK"
