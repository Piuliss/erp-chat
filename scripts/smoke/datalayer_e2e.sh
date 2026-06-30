#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
API="${API_URL:-http://localhost:8080}"
TENANT="${TENANT_ID:-11111111-1111-1111-1111-111111111111}"

echo "==> Health"
curl -sf "$API/api/v1/health" | grep -q ok

echo "==> Login"
TOKEN=$(curl -sf -X POST "$API/api/v1/auth/login" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"dev@erpchat.local\",\"tenant_id\":\"$TENANT\"}" | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")
AUTH="Authorization: Bearer $TOKEN"

echo "==> Data source + catalog sync"
DS=$(curl -sf -X POST "$API/api/v1/data-sources" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"name":"Smoke PG","type":"direct","host":"product-db","port":5432,"database_name":"erpchat","username":"erpchat","password":"erpchat","ssl_mode":"disable","schema_allowlist":["public"]}')
DSID=$(echo "$DS" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
curl -sf -X POST "$API/api/v1/data-sources/$DSID/catalog/sync" -H "$AUTH" >/dev/null

IDS=$(curl -sf "$API/api/v1/catalog/entities" -H "$AUTH" | python3 -c "import sys,json; print(json.dumps([e['id'] for e in json.load(sys.stdin)]))")
curl -sf -X POST "$API/api/v1/catalog/approve-batch" -H "$AUTH" -H 'Content-Type: application/json' -d "{\"ids\":$IDS}" >/dev/null
curl -sf -X POST "$API/api/v1/catalog/metrics/seed" -H "$AUTH" >/dev/null

echo "==> Chat SQL"
SESS=$(curl -sf -X POST "$API/api/v1/chat/sessions" -H "$AUTH" -H 'Content-Type: application/json' -d '{}')
SID=$(echo "$SESS" | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
curl -sf -X POST "$API/api/v1/chat/sessions/$SID/messages" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"content":"¿Cuántos tenants hay?"}' | python3 -c "import sys,json; d=json.load(sys.stdin); assert d.get('route') in ('sql','clarify')"

echo "==> Document RAG"
curl -sf -X POST "$API/api/v1/documents" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"title":"Política devoluciones","content":"Las devoluciones se aceptan dentro de 30 días."}' >/dev/null

echo "==> Golden score (manual ratings skipped in smoke)"
curl -sf "$API/api/v1/setup/golden-test/questions?connector=lumi" -H "$AUTH" | python3 -c "import sys,json; assert len(json.load(sys.stdin))>=1"

echo "OK smoke datalayer e2e"
