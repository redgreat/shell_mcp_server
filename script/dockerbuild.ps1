#!/usr/bin/env pwsh
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)

if (-not (Test-Path 'configs/config.yaml')) {
  throw '缺少 configs/config.yaml，请先复制 configs/config.yaml.sample。'
}
New-Item -ItemType Directory -Force 'logs' | Out-Null
docker compose -f docker-compose-local.yml up -d --build --remove-orphans
if ($LASTEXITCODE) { exit $LASTEXITCODE }
docker compose -f docker-compose-local.yml ps
Write-Host "Shell MCP Server 已启动: http://127.0.0.1:8080"
