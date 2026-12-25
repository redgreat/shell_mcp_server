#!/usr/bin/env pwsh
param([string]$Action = "deploy")
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)

switch ($Action) {
  "deploy" {
    if (-not (Test-Path 'configs/config.yaml')) { throw '缺少 configs/config.yaml' }
    New-Item -ItemType Directory -Force 'logs' | Out-Null
    docker compose -f docker-compose.yml pull
    if ($LASTEXITCODE) { exit $LASTEXITCODE }
    docker compose -f docker-compose.yml up -d --remove-orphans
    if ($LASTEXITCODE) { exit $LASTEXITCODE }
    docker compose -f docker-compose.yml ps
  }
  "deploy-with-db" {
    if (-not (Test-Path 'configs/config.yaml')) { throw '缺少 configs/config.yaml' }
    New-Item -ItemType Directory -Force 'logs' | Out-Null
    docker compose -f docker-compose.yml --profile with-db up -d --remove-orphans
    if ($LASTEXITCODE) { exit $LASTEXITCODE }
    docker compose -f docker-compose.yml --profile with-db ps
  }
  "down"   { docker compose -f docker-compose.yml down }
  "logs"   { docker compose -f docker-compose.yml logs -f app }
  "status" { docker compose -f docker-compose.yml ps }
  default  { throw "用法: .\script\redeploy.ps1 [deploy|deploy-with-db|down|logs|status]" }
}
