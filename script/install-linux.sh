#!/usr/bin/env bash
set -euo pipefail

# 在 Linux 管理机上执行一键安装与 systemd 服务注册（需 root 或 sudo 权限）
install_dir="${1:-/opt/shell-mcp-server}"
src_dir="$(cd "$(dirname "$0")/.." && pwd)"

echo "==> 安装 Shell MCP Server 到 ${install_dir} ..."
mkdir -p "${install_dir}/configs" "${install_dir}/logs" "${install_dir}/data" "${install_dir}/web"
cp -f "${src_dir}/shell_mcp_server" "${install_dir}/shell_mcp_server"
chmod +x "${install_dir}/shell_mcp_server"
cp -rf "${src_dir}/web/dist" "${install_dir}/web/"

if [[ ! -f "${install_dir}/configs/config.yaml" ]]; then
  cp -f "${src_dir}/configs/config.yaml.sample" "${install_dir}/configs/config.yaml"
  echo "已生成默认配置 ${install_dir}/configs/config.yaml，请先修改数据库密码、master_key 与 jwt_secret！"
fi

if [[ -f "${src_dir}/deploy/shell-mcp-server.service" && -d /etc/systemd/system ]]; then
  cp -f "${src_dir}/deploy/shell-mcp-server.service" /etc/systemd/system/shell-mcp-server.service
  systemctl daemon-reload
  systemctl enable shell-mcp-server
  systemctl restart shell-mcp-server
  systemctl --no-pager status shell-mcp-server || true
  echo "已通过 systemd 启动 shell-mcp-server。"
else
  echo "未检测到 systemd，可直接运行: cd ${install_dir} && ./shell_mcp_server"
fi
