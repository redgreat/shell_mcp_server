#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

compose=(docker compose -f docker-compose.yml)
case "${1:-deploy}" in
  deploy)
    [[ -f configs/config.yaml ]] || { echo "缺少 configs/config.yaml" >&2; exit 1; }
    mkdir -p logs
    "${compose[@]}" pull
    "${compose[@]}" up -d --remove-orphans
    "${compose[@]}" ps
    ;;
  deploy-with-db)
    [[ -f configs/config.yaml ]] || { echo "缺少 configs/config.yaml" >&2; exit 1; }
    mkdir -p logs
    "${compose[@]}" --profile with-db pull
    "${compose[@]}" --profile with-db up -d --remove-orphans
    "${compose[@]}" --profile with-db ps
    ;;
  down) "${compose[@]}" down ;;
  logs) "${compose[@]}" logs -f app ;;
  status) "${compose[@]}" ps ;;
  *) echo "用法: $0 [deploy|deploy-with-db|down|logs|status]" >&2; exit 2 ;;
esac
