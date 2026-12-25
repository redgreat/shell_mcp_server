#!/usr/bin/env pwsh
param([string]$Version = "")
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)

$dirty = git status --porcelain
if ($dirty) { throw '工作区不干净，请先提交或暂存改动。' }

git fetch --tags origin
if (-not $Version) {
  $latest = (git tag --list 'v[0-9]*.[0-9]*.[0-9]*' --sort=-version:refname | Select-Object -First 1)
  if (-not $latest) {
    $Version = "v0.1.0"
  } else {
    $parts = $latest.TrimStart([char]'v').Split('.')
    $Version = "v$($parts[0]).$($parts[1]).$([int]$parts[2] + 1)"
  }
}
if ($Version -notmatch '^v\d+\.\d+\.\d+$') {
  throw '版本必须为 vMAJOR.MINOR.PATCH，例如 v0.1.0'
}

go vet ./...
if ($LASTEXITCODE) { exit $LASTEXITCODE }
go test ./...
if ($LASTEXITCODE) { exit $LASTEXITCODE }
Push-Location web
try {
  npm run build
  if ($LASTEXITCODE) { throw '前端构建失败' }
} finally { Pop-Location }

git tag -a $Version -m "Release $Version"
if ($LASTEXITCODE) { exit $LASTEXITCODE }
git push origin $Version
if ($LASTEXITCODE) { exit $LASTEXITCODE }
Write-Host "已推送 $Version，GitHub Actions 将自动发布镜像与 Linux 二进制包。"
