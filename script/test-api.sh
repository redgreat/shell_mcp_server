#!/usr/bin/env bash
set -euo pipefail

base_url="${1:-http://127.0.0.1:8080}"

echo "==> 1. 健康检查"
curl -fsS "${base_url}/health"
echo ""

echo "==> 2. 管理员登录并获取 Token"
login_resp="$(curl -fsS -X POST "${base_url}/api/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}')"
echo "$login_resp"
token="$(echo "$login_resp" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')"
if [[ -z "$token" ]]; then
  echo "登录未获取到 token（若已修改默认密码，请在脚本中替换为实际密码）" >&2
  exit 1
fi

echo "==> 3. 查询当前用户资料"
curl -fsS "${base_url}/api/profile" -H "Authorization: Bearer ${token}"
echo ""

echo "==> 4. 查询总览统计"
curl -fsS "${base_url}/api/dashboard/stats" -H "Authorization: Bearer ${token}"
echo ""

echo "==> 冒烟测试完成"
