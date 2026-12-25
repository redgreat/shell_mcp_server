# Shell MCP Server

部署在单台 Linux 管理机上的统一 **SSH / Shell 运维 MCP 服务端与后台权限管控平台**。AI 客户端（Cursor / Trae / Claude Code / 自定义 Agent）通过标准 MCP 协议与管理端签发的访问密钥接入本机，无需直接接触目标 Linux 机器的 SSH 密码或私钥；管理员通过 Web 后台统一分配账号、RBAC 角色权限、目标 SSH 主机、主机级操作权限、IP 白名单与命令安全策略，所有远程命令执行均受安全审查与双审计日志保护。

- **MCP 协议与后台权限模型参考**：`db_mcp_server`
- **Go 项目架构、Svelte 前端与打包发布流程参考**：`mergewong`

---

## 核心能力与真实边界

| 模块 | 当前骨架已实现 | 边界与说明 |
|---|---|---|
| **MCP 服务端** | 单端口同时支持 Streamable HTTP (`POST /mcp`)、SSE (`GET /mcp/sse` + `POST /mcp/message`) 与简化 HTTP (`GET /mcp/tools` / `POST /mcp/call`)，统一 `ToolRegistry` 按密钥权限过滤工具 | 支持 `2024-11-05` / `2025-03-26` / `2025-06-18` 协议版本 |
| **SSH 远程执行** | 纯 Go (`golang.org/x/crypto/ssh` + `pkg/sftp`)，支持密码与私钥认证、空闲连接池、超时控制、输出截断、SFTP 文件读写 | 面向 Linux 非交互式命令；如需交互式 Web Terminal 可在后续阶段独立扩展 |
| **账号与权限体系** | 后台 JWT + `user_sessions` 吊销 + `token_version` 强制失效；完整 RBAC (`users` / `roles` / `permissions` / `role_permissions`)；MCP 运行态「访问密钥 × 目标主机」细粒度授权 (`read_only` / `restricted_exec` / `full_exec` + 细粒度开关 + IP/CIDR 白名单) | 默认不启用高危命令放行，需按主机显式配置 |
| **安全审查与审计** | 内置高危命令拦截 + 全局安全策略表 + 主机级命令白/黑名单 + SFTP 路径防穿越 + 输出敏感信息脱敏 + 双审计日志 (`audit_logs` / `system_logs`) | 审计写库失败仅记告警日志，不阻断正常业务 |
| **AI 接入** | 外部 AI IDE / Agent 通过 MCP 协议直接接入；后台预留可选内置 LLM 配置 (`ai_configs`) | 内置 LLM 增强属于可选扩展，默认关闭 |
| **前后端与发布** | Go + Gin + GORM(PostgreSQL) + Svelte 5 (runes) + Vite 8；支持 Linux 静态二进制打包 + systemd 单机部署、Docker Compose 与 GitHub Actions CI/CD | 数据库仅支持 PostgreSQL 14+ |

---

## 技术栈

- **后端**：Go 1.22+ · Gin · GORM (PostgreSQL) · Viper · `golang.org/x/crypto/ssh` · `github.com/pkg/sftp`
- **前端**：Vite 8 · Svelte 5（Runes）· `@lucide/svelte` · CSS 变量暗/亮双主题
- **数据库**：PostgreSQL 14+
- **部署**：Linux 静态二进制 (`CGO_ENABLED=0`) + systemd，或 Docker / Docker Compose + Caddy 反代

---

## 目录结构与文档导航

- `AGENTS.md` — AI 编码智能体与开发协作总约束（**修改代码前必读**）
- `.ide_mcp_rules.md` — AI 客户端调用本 MCP 服务的行为规范
- `doc/ARCHITECTURE.md` — 系统架构、双层权限模型、数据库 ER 与威胁模型
- `doc/BACKEND_DEV_SPEC.md` — Go 后端开发规范
- `doc/FRONTEND_DEV_SPEC.md` — Svelte 5 前端开发规范
- `doc/PACKAGING_RELEASE.md` — Linux 打包、systemd 部署、Docker/Caddy 与发版规范
- `configs/config.yaml.sample` — 配置文件示例（复制为 `configs/config.yaml` 后使用）
- `sql/init.sql` — PostgreSQL 基线建表与默认 RBAC 初始化脚本
- `script/` — 本地启动、Linux 打包、一键安装、Docker 启停与发版脚本
- `cmd/devserver` — 本地开发入口（嵌入式 PostgreSQL，无需 Docker 与外部数据库）

---

## 快速开始

### 0. 零依赖本地体验（推荐先跑这个）

不需要 Docker、不需要安装 PostgreSQL，一条命令即可跑起完整服务（管理台 + MCP 接口）。首次运行会自动下载约 22MB 的 PostgreSQL 二进制并缓存在 `data/dev-pg/`，之后秒级启动。

```bash
# Linux / macOS
bash script/dev.sh

# Windows PowerShell
.\script\dev.ps1
```

或直接：

```bash
go run ./cmd/devserver
```

启动后访问 `http://127.0.0.1:8080`，默认管理员 `admin / admin123`。该模式仅用于本地开发调试，使用固定的开发密钥与嵌入式数据库，**不可用于生产**。

可选环境变量：`DEV_HTTP_PORT`（默认 8080）、`DEV_PG_PORT`（默认 55432）、`DEV_PG_MIRROR`（PostgreSQL 二进制下载源，默认阿里云 Maven 镜像）。

### 1. 准备 PostgreSQL 与配置文件

本服务**不内置数据库**，需自行准备一个 PostgreSQL 14+ 实例（Compose 文件同样不包含数据库服务）。

```sql
-- 用具备 CREATEDB 权限的账号执行（如 postgres 超级用户）
CREATE USER shell_mcp WITH PASSWORD 'your-strong-password';
CREATE DATABASE shell_mcp_server OWNER shell_mcp ENCODING 'UTF8' TEMPLATE template0;
```

```bash
cp configs/config.yaml.sample configs/config.yaml
# 修改 configs/config.yaml 的 database 段（host/port/database/username/password）
# 以及 security.master_key 与 security.jwt_secret
```

> 表结构无需手工创建：服务启动会自动迁移建表并初始化默认角色、权限点、管理员与安全规则（也可选手工执行 `sql/init.sql`，两者幂等）。
> 容器部署且 PostgreSQL 跑在宿主机时，`database.host` 填 `host.docker.internal`。详见 [doc/PACKAGING_RELEASE.md](doc/PACKAGING_RELEASE.md) 第 3.4 节。

### 2. 构建前端并启动后端

Linux / macOS：

```bash
cd web && npm install && npm run build && cd ..
go run ./cmd/server
```

Windows PowerShell：

```powershell
Copy-Item configs\config.yaml.sample configs\config.yaml
.\script\start.ps1
```

启动后访问 `http://127.0.0.1:8080`，默认管理员账号 `admin / admin123`（**首次登录后请立即修改密码**）。

### 3. 标准配置流程

1. **添加目标主机**：进入「目标 SSH 主机」，录入目标 Linux 机器并点击「测试」验证连通性。
2. **创建 MCP 访问密钥**：进入「MCP 访问密钥」生成访问密钥（明文仅展示一次，妥善保存），按需配置客户端 IP/CIDR 白名单。
3. **分配主机权限**：进入「主机授权与策略」，将访问密钥与目标主机绑定，选择权限档位（如 `read_only` 或 `restricted_exec`）并配置命令白/黑名单与允许目录。
4. **AI 客户端接入**：在「AI / MCP 接入」或「MCP 访问密钥」页复制 Streamable HTTP 或 SSE 配置 JSON 到 Cursor / Trae / Claude Code，即可安全调用 `list_hosts`、`exec_shell` 等 MCP 工具。
5. **审计追踪**：在「审计日志」页查看每一条远程命令、脱敏输出、耗时、风险等级与拦截原因。

---

## 打包发布与 Linux 部署

- **打 Linux 单机发布包（含二进制 + 前端 + SQL + systemd 单元）**：
  ```powershell
  .\script\build-linux.ps1 -Version 0.1.0
  ```
  或在 Linux / macOS 执行：
  ```bash
  bash script/build-linux.sh 0.1.0
  ```
  将生成的 `dist/shell_mcp_server-0.1.0-linux-amd64.tar.gz` 上传至目标 Linux 管理机，解压后运行 `sudo bash script/install-linux.sh` 即可注册为 systemd 服务开机自启。
- **Docker 部署**：详见 [doc/PACKAGING_RELEASE.md](doc/PACKAGING_RELEASE.md)。

---

## 安全提醒

1. 生产环境部署前**必须修改** `security.master_key`、`security.jwt_secret`、PostgreSQL 密码以及默认管理员 `admin` 密码。
2. `configs/config.yaml`、`.env` 与任何真实私钥/密钥**严禁**提交到 Git 仓库。
3. 生产对外暴露 MCP 服务时，建议通过 Caddy / Nginx 配置 HTTPS、为每个 AI 密钥配置 IP/CIDR 白名单，并按最小权限原则优先分配 `read_only` 或带白名单的 `restricted_exec` 档位。
