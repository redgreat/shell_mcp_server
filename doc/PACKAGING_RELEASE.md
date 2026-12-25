# 构建、打包发布与 Linux 单机部署规范（`doc/PACKAGING_RELEASE.md`）

本文档约定 **Shell MCP Server** 的本地开发、Linux 静态二进制打包与 systemd 单机部署、Docker 容器编排、Caddy 反向代理接入以及 GitHub Actions CI/CD 发版流程。

---

## 1. 本地开发与联调

### 1.1 前置条件
- Go 1.22 或更高版本
- Node.js 20+ / 22+（含 npm）
- 可访问的 PostgreSQL 14+ 数据库（**仅「外部数据库模式」需要**，见 1.3）

### 1.2 零依赖本地开发模式（无需 Docker 与外部数据库）

`cmd/devserver` 会在启动时自动拉起一个**嵌入式 PostgreSQL**（真实 PostgreSQL 二进制子进程，非 Docker 镜像），并自动执行建表、RBAC 与默认管理员初始化，适合本地快速联调：

```bash
# Linux / macOS
bash script/dev.sh

# Windows PowerShell
.\script\dev.ps1

# 或直接
go run ./cmd/devserver
```

行为说明：

| 项 | 说明 |
|---|---|
| 管理台地址 | `http://127.0.0.1:8080`（可用 `DEV_HTTP_PORT` 覆盖） |
| 数据库 | 嵌入式 PostgreSQL 16，监听 `127.0.0.1:55432`（可用 `DEV_PG_PORT` 覆盖） |
| 数据目录 | `data/dev-pg/`（已加入 `.gitignore`，首次启动自动 initdb，之后复用） |
| 二进制缓存 | 首次运行从 Maven 下载约 22MB 的 PostgreSQL 二进制并缓存；可用 `DEV_PG_MIRROR` 更换下载源（默认阿里云镜像） |
| 默认账号 | `admin / admin123` |
| 停止方式 | `Ctrl+C` 会同时优雅停止服务与嵌入式数据库进程 |

> **安全提醒**：该模式使用固定的开发用 `master_key` / `jwt_secret`，且监听回环地址，**仅用于本地开发调试，严禁用于生产环境**。生产部署请使用 `cmd/server` + 独立 PostgreSQL（见第 2、3 节）。

### 1.3 外部数据库模式（贴近生产）

### 1.3.1 初始化配置文件

```bash
# Linux / macOS
cp configs/config.yaml.sample configs/config.yaml

# Windows PowerShell
Copy-Item configs\config.yaml.sample configs\config.yaml
```

按需修改 `configs/config.yaml` 中的 `database.*`、`security.master_key` 与 `security.jwt_secret`。

### 1.3.2 一体化启动（构建前端并由 Go 同源托管）

```bash
# Linux / macOS
bash script/start.sh

# Windows PowerShell
.\script\start.ps1
```

启动后访问 `http://127.0.0.1:8080`；可执行基础接口冒烟检查：

```bash
bash script/test-api.sh http://127.0.0.1:8080
```

### 1.4 前后端分离热更新开发

1. 终端一启动 Go 后端：`go run ./cmd/server`（或本地开发模式 `go run ./cmd/devserver`，监听 `127.0.0.1:8080`）
2. 终端二启动 Vite 开发服务器：`cd web && npm run dev`（监听 `http://127.0.0.1:5173`，自动代理 `/api`、`/mcp`、`/health` 到 `127.0.0.1:8080`）

---

## 2. Linux 单机静态打包与 systemd 部署（推荐无 Docker 场景）

由于后端使用纯 Go SSH/SFTP 实现，可直接从 Windows / macOS / Linux 一键交叉编译出无 CGO 依赖的 **Linux 静态二进制 + 前端静态资源 + systemd 单元** 完整发布包。

### 2.1 在开发机构建 Linux 发布包

```bash
# Linux / macOS（默认 amd64，可传版本号如 0.1.0）
bash script/build-linux.sh 0.1.0

# Windows PowerShell
.\script\build-linux.ps1 -Version 0.1.0 -Arch amd64
```

产物生成在 `dist/` 目录：
- Linux/macOS：`dist/shell_mcp_server-0.1.0-linux-amd64.tar.gz`
- Windows：`dist/shell_mcp_server-0.1.0-linux-amd64/` 与对应 `.zip`（上传 Linux 机器也推荐在 Linux/Git-Bash 下用 `build-linux.sh` 生成 `.tar.gz`，或用 `scp` 上传目录）

发布包目录结构：
```text
shell_mcp_server-0.1.0-linux-amd64/
├── shell_mcp_server                # Linux 静态可执行文件
├── web/dist/                       # Svelte 5 构建产物
├── configs/config.yaml.sample      # 配置模板
├── sql/init.sql                    # PostgreSQL 初始化 DDL
├── deploy/shell-mcp-server.service # systemd 服务单元
├── script/install-linux.sh         # Linux 一键安装脚本
└── README.md
```

### 2.2 在 Linux 管理机安装并注册 systemd 服务

```bash
tar -xzf shell_mcp_server-0.1.0-linux-amd64.tar.gz
cd shell_mcp_server-0.1.0-linux-amd64
sudo bash script/install-linux.sh /opt/shell-mcp-server
```

安装完成后：
1. 编辑 `/opt/shell-mcp-server/configs/config.yaml`，配置 PostgreSQL 连接信息与强随机 `master_key` / `jwt_secret`。
2. 若使用 `deploy/shell-mcp-server.service` 内置的安全加固项（`ProtectSystem=strict`），确保运行用户对 `/opt/shell-mcp-server/logs` 与 `/opt/shell-mcp-server/data` 有写权限。
3. 重启并查看状态：

```bash
sudo systemctl restart shell-mcp-server
sudo systemctl status shell-mcp-server
sudo journalctl -u shell-mcp-server -f
```

---

## 3. Docker 与 Docker Compose 部署

### 3.1 镜像构建规范

本项目提供两套行为完全一致的多阶段 Dockerfile（统一暴露 `8080` 端口，内置 `openssh-client` 与 `tzdata`）：
- `Dockerfile`：使用官方基础镜像（`node:22-alpine`、`golang:1.23-alpine`、`alpine:3.22`），供 CI/CD 与海外网络环境使用。
- `DockerfileLocal`：使用国内镜像源（DaoCloud 镜像代理、npmmirror、goproxy.cn、阿里云 apk 源），适合国内本地快速构建。

### 3.2 本地一键启动

```bash
# 确保 configs/config.yaml 已存在且 database 段指向一个可用的 PostgreSQL
bash script/dockerbuild.sh
# Windows PowerShell: .\script\dockerbuild.ps1
```

`docker-compose-local.yml` 只构建并运行基于 `DockerfileLocal` 的 `shell_mcp_server:local` 应用容器，**不内置 PostgreSQL**（见 3.4）。

### 3.3 生产服务器部署与更新

1. 在服务器准备 `configs/config.yaml`（`database` 段指向你的 PostgreSQL）与 `.env`（可参考 `.env.deploy.example` 配置镜像地址和端口）。
2. 执行部署：
   ```bash
   bash script/redeploy.sh deploy
   ```
3. 常用运维命令：`bash script/redeploy.sh [deploy|down|logs|status]`。

### 3.4 数据库准备（需自行创建）

Compose 文件不包含数据库服务，请自行准备一个 **PostgreSQL 14+** 实例，然后：

**1）创建数据库与专用账号**（用具备 CREATEDB 权限的账号执行，如 `postgres` 超级用户）：

```sql
CREATE USER shell_mcp WITH PASSWORD 'your-strong-password';
CREATE DATABASE shell_mcp_server OWNER shell_mcp ENCODING 'UTF8' TEMPLATE template0;
```

**2）修改连接配置**：编辑 `configs/config.yaml` 的 `database` 段：

```yaml
database:
  host: "127.0.0.1"          # 容器部署且 PG 在宿主机时填 host.docker.internal
  port: 5432
  database: "shell_mcp_server"
  username: "shell_mcp"
  password: "your-strong-password"
  sslmode: "disable"          # disable / require / verify-full
  timezone: "Asia/Shanghai"
```

**3）表结构无需手工创建**：服务启动时会自动迁移建表并初始化默认角色、权限点、管理员（`admin / admin123`）与安全规则。
也可选手工执行 `sql/init.sql` 作为基线（两者幂等，任选其一）。

> `configs/config.yaml` 是唯一数据库连接来源；`.env` 只用于镜像地址与端口等部署变量。

---

## 4. 反向代理与 MCP SSE / Streamable HTTP 接入要点

生产环境对外提供服务时，建议在前方部署 **Caddy**（参考 `caddy/docker-compose.yml` 与 `caddy/conf/Caddy.example`）或 **Nginx** 并启用 HTTPS。

> **重要**：MCP 的 SSE 长连接（`GET /mcp/sse`）对代理缓冲和协议版本非常敏感，配置反代时必须满足：
> 1. **关闭代理响应缓冲**：Caddy 设置 `flush_interval -1`；Nginx 设置 `proxy_buffering off;`。
> 2. **使用 HTTP/1.1 透传**：Caddy 设置 `transport http { versions 1.1 }`；Nginx 设置 `proxy_http_version 1.1; proxy_set_header Connection "";`。
> 3. **透传真实客户端 IP**：确保 `X-Real-IP`、`X-Forwarded-For`、`X-Forwarded-Proto`、`Host` 正确传给后端，以便 IP/CIDR 白名单准确匹配客户端来源地址。
> 4. **适当放宽读超时**：Nginx 建议对 `/mcp/sse` 设置 `proxy_read_timeout 3600s;`，防止长连接被代理提前断开。

---

## 5. CI/CD 自动测试与发版流程

参考 `mergewong` 的发版习惯，仓库内置两条 GitHub Actions 工作流：

1. **持续集成（`.github/workflows/test.yml`）**：
   - 触发条件：推送到 `main` 分支或提交 Pull Request。
   - 并行执行：`go vet ./...` + `go test -v ./...`（带 PostgreSQL 16 服务容器）与 `web/` 前端构建。
2. **版本发布（`.github/workflows/release.yml`）**：
   - 触发条件：推送 `v*` 语义化版本标签（如 `v0.1.0`）或手动 `workflow_dispatch`。
   - 执行动作：运行测试与前端构建 → 交叉编译 Linux `amd64` / `arm64` 静态发布包并附加到 GitHub Release → Buildx 构建多架构 Docker 镜像推送至 GHCR。
3. **一键打标发版脚本**：
   ```bash
   # Linux / macOS（未传参数时自动基于最新 vX.Y.Z 递增 patch）
   bash script/release.sh v0.1.0

   # Windows PowerShell
   .\script\release.ps1 -Version v0.1.0
   ```
