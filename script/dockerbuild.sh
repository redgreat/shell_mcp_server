#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

[[ -f configs/config.yaml ]] || { echo "缺少 configs/config.yaml，请先复制 configs/config.yaml.sample" >&2; exit 1; }
mkdir -p logs
docker compose -f docker-compose-local.yml up -d --build --remove-orphans
docker compose -f docker-compose-local.yml ps
echo "Shell MCP Server 已启动: http://127.0.0.1:${SHELL_MCP_PORT:-8080}"
