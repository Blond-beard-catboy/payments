#!/usr/bin/env bash
set -euo pipefail

API_URL="${API_URL:-http://127.0.0.1:8080}"
PROMETHEUS_URL="${PROMETHEUS_URL:-http://127.0.0.1:9090}"
LOKI_URL="${LOKI_URL:-http://127.0.0.1:3100}"
ALLOY_URL="${ALLOY_URL:-http://127.0.0.1:12345}"
GRAFANA_URL="${GRAFANA_URL:-http://127.0.0.1:3000}"

check() {
  local name="$1"
  shift
  if "$@" >/dev/null; then
    printf 'PASS %s\n' "$name"
  else
    printf 'FAIL %s\n' "$name" >&2
    exit 1
  fi
}

wait_for() {
  local name="$1"
  local url="$2"
  for attempt in $(seq 1 60); do
    if curl -fsS "$url" >/dev/null 2>&1; then
      printf 'PASS %s ready\n' "$name"
      return 0
    fi
    sleep 1
  done
  echo "FAIL timed out waiting for $name at $url" >&2
  return 1
}

wait_for "API and PostgreSQL" "$API_URL/readyz"
wait_for "Prometheus" "$PROMETHEUS_URL/-/ready"
wait_for "Loki" "$LOKI_URL/ready"
wait_for "Alloy" "$ALLOY_URL/-/ready"
wait_for "Grafana" "$GRAFANA_URL/api/health"

check "API liveness" curl -fsS "$API_URL/healthz"
check "service info" curl -fsS "$API_URL/api/v1/info"
check "list records" curl -fsS "$API_URL/api/v1/records"
check "Prometheus metrics endpoint" curl -fsS "$API_URL/metrics"

for target in api prometheus alloy; do
  target_up=false
  for attempt in $(seq 1 30); do
    targets="$(curl -fsS "$PROMETHEUS_URL/api/v1/targets")"
    if printf '%s' "$targets" | jq -e --arg target "$target" '[.data.activeTargets[] | select(.labels.job == $target and .health == "up")] | length == 1' >/dev/null; then
      target_up=true
      break
    fi
    sleep 2
  done
  if [ "$target_up" != true ]; then
    echo "FAIL Prometheus target $target did not become UP" >&2
    exit 1
  fi
  printf 'PASS Prometheus target %s is UP\n' "$target"
done

rules="$(curl -fsS "$PROMETHEUS_URL/api/v1/rules")"
for rule in ServiceTargetDown ServiceHighHTTP5xxRate ServiceHighP95Latency PlatformObservabilityTargetDown; do
  if ! printf '%s' "$rules" | jq -e --arg rule "$rule" '[.data.groups[].rules[] | select(.name == $rule)] | length == 1' >/dev/null; then
    echo "FAIL Prometheus rule $rule is missing" >&2
    exit 1
  fi
done
printf 'PASS four service and observability alert rules loaded\n'

response="$(curl -fsS -X POST "$API_URL/api/v1/records" \
  -H 'Content-Type: application/json' \
  -d '{"name":"platform smoke test"}')"
printf '%s' "$response" | grep -q 'platform smoke test'
printf 'PASS create and persist record\n'

logs_found=false
for attempt in $(seq 1 30); do
  start="$(date -u -d '5 minutes ago' +%s%N)"
  end="$(date -u +%s%N)"
  logs="$(curl -fsSG "$LOKI_URL/loki/api/v1/query_range" \
    --data-urlencode 'query={job="payments"} |= "/api/v1/records"' \
    --data-urlencode "start=$start" \
    --data-urlencode "end=$end" \
    --data-urlencode 'limit=20')"
  if printf '%s' "$logs" | jq -e '.data.result | length > 0' >/dev/null; then
    logs_found=true
    break
  fi
  sleep 1
done
if [ "$logs_found" != true ]; then
  echo "FAIL API request logs were not found in Loki" >&2
  exit 1
fi
printf 'PASS API request logs are available in Loki\n'

printf 'All smoke checks passed for payments.\n'
