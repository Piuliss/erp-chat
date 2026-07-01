#!/usr/bin/env bash
# Levanta erp-chat unido a la red `infrastructure` de AdminEase (dev-infra.sh).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if ! docker network inspect infrastructure >/dev/null 2>&1; then
  echo "Error: red Docker 'infrastructure' no existe."
  echo "Levantá Lumi primero:"
  echo "  cd ../AdminEase && ./scripts/dev-infra.sh up -d"
  exit 1
fi

ENV_FILE="${ENV_FILE:-.env}"
COMPOSE_ARGS=(-f docker-compose.yml -f docker-compose.lumi-dev.yml)
if [[ -f "$ENV_FILE" ]]; then
  COMPOSE_ARGS=(--env-file "$ENV_FILE" "${COMPOSE_ARGS[@]}")
fi

echo "Red infrastructure detectada. Levantando erp-chat con acceso a PG Lumi…"
exec docker compose "${COMPOSE_ARGS[@]}" up -d --build "$@"
