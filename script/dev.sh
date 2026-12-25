#!/usr/bin/env bash
# 本地开发模式：自动启动嵌入式 PostgreSQL（无需 Docker / 无需安装数据库）
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ ! -d web/node_modules ]]; then
  echo "==> 安装前端依赖..."
  (cd web && npm install --no-audit)
fi

echo "==> 构建前端产物..."
(cd web && npm run build)

echo "==> 启动本地开发服务（嵌入式 PostgreSQL + 管理台）..."
exec go run ./cmd/devserver