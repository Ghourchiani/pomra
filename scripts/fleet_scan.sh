#!/usr/bin/env bash
# Local fleet: parallel pomra processes (one per target index) — Docker/K8s-free.
# Usage: scripts/fleet_scan.sh examples/targets/fleet.example.json duplicate_initial
set -euo pipefail
FILE="${1:?targets file}"
SCENARIO="${2:-duplicate_initial}"
N=$(python3 -c "import json,sys; d=json.load(open(sys.argv[1])); print(len(d.get('targets',d if isinstance(d,list) else [d])))" "$FILE")
echo "fleet: $N targets from $FILE"
pids=()
fails=0
for i in $(seq 0 $((N - 1))); do
  ./bin/pomra scan --scenario "$SCENARIO" --targets-file "$FILE" --target-index "$i" --allow-private true --format json \
    >"/tmp/pomra-fleet-$i.json" 2>"/tmp/pomra-fleet-$i.err" &
  pids+=($!)
done
for i in "${!pids[@]}"; do
  if ! wait "${pids[$i]}"; then
    echo "index $i exit non-zero (see /tmp/pomra-fleet-$i.err)" >&2
    fails=$((fails + 1))
  fi
done
echo "fleet done: ok=$((N - fails)) fail_or_inc_pods=$fails"
exit 0
