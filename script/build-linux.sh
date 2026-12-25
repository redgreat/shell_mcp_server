#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

version="${1:-dev}"
arch="${GOARCH:-amd64}"
commit="$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"
build_time="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

echo "==> 1/3 构建 Svelte 前端产物..."
(cd web && npm run build)

echo "==> 2/3 交叉编译 Linux 静态二进制 (linux/${arch}, version=${version})..."
stage_dir="dist/shell_mcp_server-${version}-linux-${arch}"
rm -rf "$stage_dir"
mkdir -p "${stage_dir}/configs" "${stage_dir}/logs" "${stage_dir}/data" "${stage_dir}/sql" "${stage_dir}/deploy" "${stage_dir}/script"

CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath \
  -ldflags="-s -w -X github.com/redgreat/shell_mcp_server/internal/config.Version=${version} -X github.com/redgreat/shell_mcp_server/internal/config.Commit=${commit} -X github.com/redgreat/shell_mcp_server/internal/config.BuildTime=${build_time}" \
  -o "${stage_dir}/shell_mcp_server" ./cmd/server

echo "==> 3/3 组装 Linux 发布包..."
cp -r web/dist "${stage_dir}/web_dist_tmp"
mkdir -p "${stage_dir}/web"
mv "${stage_dir}/web_dist_tmp" "${stage_dir}/web/dist"
cp configs/config.yaml.sample "${stage_dir}/configs/"
cp sql/init.sql "${stage_dir}/sql/"
cp deploy/shell-mcp-server.service "${stage_dir}/deploy/"
cp script/install-linux.sh "${stage_dir}/script/"
cp README.md "${stage_dir}/" 2>/dev/null || true

tar -czf "${stage_dir}.tar.gz" -C dist "$(basename "$stage_dir")"
echo "打包完成: ${stage_dir}.tar.gz"
