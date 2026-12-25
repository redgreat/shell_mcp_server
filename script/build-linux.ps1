#!/usr/bin/env pwsh
param(
  [string]$Version = "dev",
  [string]$Arch = "amd64"
)
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)

$commit = (git rev-parse --short HEAD 2>$null)
if (-not $commit) { $commit = "unknown" }
$buildTime = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
$ldflags = "-s -w -X github.com/redgreat/shell_mcp_server/internal/config.Version=$Version -X github.com/redgreat/shell_mcp_server/internal/config.Commit=$commit -X github.com/redgreat/shell_mcp_server/internal/config.BuildTime=$buildTime"

Write-Host "==> 1/3 构建 Svelte 前端产物..."
Push-Location web
try {
  npm run build
  if ($LASTEXITCODE) { throw '前端构建失败' }
} finally { Pop-Location }

Write-Host "==> 2/3 交叉编译 Linux 静态二进制 (linux/$Arch, version=$Version)..."
$stageName = "shell_mcp_server-$Version-linux-$Arch"
$stageDir = Join-Path "dist" $stageName
if (Test-Path $stageDir) { Remove-Item -Recurse -Force $stageDir }
New-Item -ItemType Directory -Force "$stageDir\configs", "$stageDir\logs", "$stageDir\data", "$stageDir\sql", "$stageDir\deploy", "$stageDir\script", "$stageDir\web" | Out-Null

$env:CGO_ENABLED = "0"
$env:GOOS = "linux"
$env:GOARCH = $Arch
try {
  go build -trimpath -ldflags="$ldflags" -o "$stageDir/shell_mcp_server" ./cmd/server
  if ($LASTEXITCODE) { throw 'Go 交叉编译失败' }
} finally {
  Remove-Item Env:CGO_ENABLED, Env:GOOS, Env:GOARCH -ErrorAction SilentlyContinue
}

Write-Host "==> 3/3 组装发布目录与压缩包..."
Copy-Item -Recurse -Force "web\dist" "$stageDir\web\dist"
Copy-Item -Force "configs\config.yaml.sample" "$stageDir\configs\"
Copy-Item -Force "sql\init.sql" "$stageDir\sql\"
Copy-Item -Force "deploy\shell-mcp-server.service" "$stageDir\deploy\"
Copy-Item -Force "script\install-linux.sh" "$stageDir\script\"
if (Test-Path "README.md") { Copy-Item -Force "README.md" "$stageDir\" }

$zipPath = "dist\$stageName.zip"
if (Test-Path $zipPath) { Remove-Item -Force $zipPath }
Compress-Archive -Path "$stageDir\*" -DestinationPath $zipPath -Force
Write-Host "打包完成: $stageDir\ 与 $zipPath"
