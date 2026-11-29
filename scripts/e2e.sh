#!/usr/bin/env bash
# DevLens end-to-end test.
#
# Requires: docker compose stack running (docker compose up -d --build).
# Usage:    scripts/e2e.sh [repo_url]
set -euo pipefail

GATEWAY="${GATEWAY_URL:-http://localhost:8080}"
REPO="${1:-https://github.com/octocat/Hello-World}"

log() { printf '\033[1;34m[e2e]\033[0m %s\n' "$*"; }
fail() { printf '\033[1;31m[e2e] FAIL:\033[0m %s\n' "$*"; exit 1; }

log "gateway=$GATEWAY repo=$REPO"

# 1. Health checks
code=$(curl -s -o /dev/null -w '%{http_code}' "$GATEWAY/healthz")
[[ "$code" == "200" ]] || fail "gateway healthz returned $code"
log "gateway health OK"

# 2. Submit job
log "submitting job..."
resp=$(curl -s -X POST "$GATEWAY/api/v1/jobs" \
  -H 'Content-Type: application/json' \
  -d "{\"source\":{\"type\":\"github\",\"url\":\"$REPO\"}}")
job_id=$(printf '%s' "$resp" | python3 -c 'import sys,json; print(json.load(sys.stdin)["data"]["jobId"])')
[[ -n "$job_id" ]] || fail "no jobId in response: $resp"
log "job=$job_id"

# 3. Poll until terminal
for _ in $(seq 1 60); do
  sleep 2
  st=$(curl -s "$GATEWAY/api/v1/jobs/$job_id" | python3 -c 'import sys,json; print(json.load(sys.stdin)["data"]["status"])')
  case "$st" in
    completed) break ;;
    failed|cancelled) fail "job ended as $st" ;;
  esac
done
[[ "$st" == "completed" ]] || fail "job did not complete (status=$st)"
log "job completed"

# 4. Fetch result
result=$(curl -s "$GATEWAY/api/v1/jobs/$job_id" | python3 -c 'import sys,json; d=json.load(sys.stdin)["data"]["result"]; print(d.get("graphId",""), d.get("reportId",""), d.get("infraReportId","") or "")')
graph_id=$(echo "$result" | awk '{print $1}')
report_id=$(echo "$result" | awk '{print $2}')
infra_id=$(echo "$result" | awk '{print $3}')
[[ -n "$graph_id" ]] || fail "no graphId in result"
[[ -n "$report_id" ]] || fail "no reportId in result"
log "graph=$graph_id report=$report_id infra=$infra_id"

# 5. Graph
curl -s "$GATEWAY/api/v1/graphs/$graph_id" | python3 -c '
import sys, json
n = json.load(sys.stdin)["data"]
nodes, edges = n["nodes"], n["edges"]
assert nodes, "graph has no nodes"
print(f"[e2e] graph has {len(nodes)} nodes, {len(edges)} edges")
'

# 6. Report download
curl -s -o /tmp/devlens-report.md -w '%{http_code}' "$GATEWAY/api/v1/reports/$report_id/download" > /tmp/dl-code
[[ "$(cat /tmp/dl-code)" == "200" ]] || fail "report download failed"
grep -q 'DevLens' /tmp/devlens-report.md || fail "report missing header"
log "report download OK"

# 7. InfraWise: if an infra report was produced, verify the API serves it.
if [[ -n "$infra_id" ]]; then
  curl -s "$GATEWAY/api/v1/infrawise/$infra_id" | python3 -c '
import sys, json
r = json.load(sys.stdin)["data"]
assert r.get("reportId"), "infra report missing reportId"
print(f"[e2e] infra report " + r.get("reportId") + ": " + str(len(r.get("resources", []))) + " resources")
'
  log "infrawise report OK"
else
  log "infrawise SKIPPED (no report produced)"
fi

log "ALL CHECKS PASSED"
