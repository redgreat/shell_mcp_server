#!/usr/bin/env pwsh
# 本地开发模式：自动启动嵌入式 PostgreSQL（无需 Docker / 无需安装数据库）
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)

if (-not (Test-Path 'web/node_modules')) {
  Write-Host "==> 安装前端依赖..."
  Push-Location web
  try {
    npm install --no-audit
    if ($LASTEXITCODE) { throw '前端依赖安装失败' }
  } finally { Pop-Location }
}

Write-Host "==> 构建前端产物..."
Push-Location web
try {
  npm run build
  if ($LASTEXITCODE) { throw '前端构建失败' }
} finally { Pop-Location }

Write-Host "==> 启动本地开发服务（嵌入式 PostgreSQL + 管理台）..."
go run ./cmd/devserver
if ($LASTEXITCODE) { exit $LASTEXITCODE }