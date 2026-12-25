#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ ! -f configs/config.yaml ]]; then
  echo "缺少 configs/config.yaml，请先执行: cp configs/config.yaml.sample configs/config.yaml" >&2
  exit 1
fi

mkdir -p logs

if [[ ! -d web/node_modules ]]; then
  (cd web && npm ci --no-audit)
fi
(cd web && npm run build)

exec go run ./cmd/server
