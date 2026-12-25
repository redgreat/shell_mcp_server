.PHONY: help web-install web-build build build-linux package-linux run dev test vet fmt lint tidy docker-build docker-up docker-down docker-logs release

APP_NAME := shell_mcp_server
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_TIME ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X github.com/redgreat/shell_mcp_server/internal/config.Version=$(VERSION) -X github.com/redgreat/shell_mcp_server/internal/config.Commit=$(COMMIT) -X github.com/redgreat/shell_mcp_server/internal/config.BuildTime=$(BUILD_TIME)

help: ## 显示可用命令
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

web-install: ## 安装前端依赖
	cd web && npm ci --no-audit

web-build: ## 构建 Svelte 前端产物到 web/dist
	cd web && npm run build

build: ## 编译本机 Go 二进制
	go build -ldflags="$(LDFLAGS)" -o $(APP_NAME) ./cmd/server

build-linux: web-build ## 构建前端并交叉编译 Linux amd64 静态二进制
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/$(APP_NAME)-linux-amd64 ./cmd/server

package-linux: ## 打包 Linux amd64 发布压缩包（含二进制、前端、SQL、配置模板与 systemd 单元）
ifeq ($(OS),Windows_NT)
	powershell -ExecutionPolicy Bypass -File script\build-linux.ps1 -Version $(VERSION)
else
	bash script/build-linux.sh $(VERSION)
endif

run: ## 本地启动服务（需存在 configs/config.yaml 与可用 PostgreSQL）
	go run ./cmd/server

dev: ## 本地开发启动（自动拉起嵌入式 PostgreSQL，无需 Docker 与外部数据库）
	go run ./cmd/devserver

test: ## 运行 Go 单元测试
	go test -v ./...

vet: ## 运行 Go 静态检查
	go vet ./...

fmt: ## 格式化 Go 代码
	go fmt ./...

lint: ## 运行 golangci-lint（若已安装）
	golangci-lint run

tidy: ## 整理 Go 依赖
	go mod tidy

docker-build: ## 构建生产 Docker 镜像
	docker build --build-arg VERSION=$(VERSION) -t $(APP_NAME):$(VERSION) .

docker-up: ## 使用本地 Compose 构建并启动应用（需先在 configs/config.yaml 配好外部 PostgreSQL）
	docker compose -f docker-compose-local.yml up -d --build --remove-orphans

docker-down: ## 停止本地 Compose 服务
	docker compose -f docker-compose-local.yml down

docker-logs: ## 查看应用容器日志
	docker compose -f docker-compose-local.yml logs -f app

release: ## 打 vX.Y.Z 版本标签并触发 CI 构建发布
ifeq ($(OS),Windows_NT)
	powershell -ExecutionPolicy Bypass -File script\release.ps1
else
	bash script/release.sh
endif
