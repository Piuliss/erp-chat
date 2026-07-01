#!/usr/bin/env bash
# E2E tests for erp-chat (API + dashboard via Playwright).
#
# Uso:
#   ./scripts/testing/run_e2e.sh           # smoke (API)
#   ./scripts/testing/run_e2e.sh full      # API + dashboard
#   ./scripts/testing/run_e2e.sh api-flow  # un spec concreto
#
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
COMPOSE_FILE="${ROOT}/docker-compose.yml"
MODE="${1:-smoke}"

wait_api() {
  echo "Waiting for API :8080..."
  for i in $(seq 1 90); do
    if curl -sf "http://localhost:8080/api/v1/health" >/dev/null 2>&1; then
      echo "API OK"
      return 0
    fi
    sleep 2
  done
  echo "API not ready"
  exit 1
}

wait_dashboard() {
  echo "Waiting for dashboard :3001..."
  for i in $(seq 1 90); do
    if curl -sf "http://localhost:3001/login" >/dev/null 2>&1; then
      echo "Dashboard OK"
      return 0
    fi
    sleep 2
  done
  echo "Dashboard not ready"
  exit 1
}

echo "[1/4] Starting stack..."
docker compose -f "$COMPOSE_FILE" up -d --build db redis api dashboard
wait_api

SPECS="tests/api-health.spec.ts"
if [ "$MODE" = "full" ]; then
  wait_dashboard
  SPECS="tests/api-health.spec.ts tests/api-flow.spec.ts tests/dashboard-login.spec.ts"
elif [ "$MODE" = "api-flow" ]; then
  SPECS="tests/api-flow.spec.ts"
fi

echo "[2/4] Installing e2e deps (if needed)..."
if [ ! -d "$ROOT/e2e/node_modules" ]; then
  docker run --rm -v "$ROOT/e2e:/app" -w /app mcr.microsoft.com/playwright:v1.49.0-jammy npm install
fi

echo "[3/4] Running Playwright ($MODE)..."
docker run --rm \
  --network host \
  -v "$ROOT/e2e:/app" \
  -w /app \
  -e CI=true \
  -e E2E_API_URL=http://localhost:8080 \
  -e E2E_DASHBOARD_URL=http://localhost:3001 \
  -e LUMI_SERVICE_KEY=lumi-dev-key \
  mcr.microsoft.com/playwright:v1.49.0-jammy \
  npx playwright test --project=api ${SPECS}

if [ "$MODE" = "full" ]; then
  docker run --rm \
    --network host \
    -v "$ROOT/e2e:/app" \
    -w /app \
    -e CI=true \
    -e E2E_DASHBOARD_URL=http://localhost:3001 \
    mcr.microsoft.com/playwright:v1.49.0-jammy \
    npx playwright test --project=dashboard tests/dashboard-login.spec.ts
fi

echo "[4/4] E2E complete"
