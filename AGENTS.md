# AGENTS.md — Shell MCP Server

> 本文件是 AI 编码智能体与开发者迭代本仓库的**第一入口与核心约束**。修改代码前先读本文件，再按索引深入 `doc/` 下的专项开发规范。
> 面向「调用本 MCP 服务执行运维的 AI 客户端（IDE / Agent）」的规范见 `.ide_mcp_rules.md`，本文件面向「本仓库的代码修改方」。

---

## 1. 项目定位与实现优先级

**Shell MCP Server** 是部署在一台 Linux 管理机上的统一运维代理与 MCP 服务端：AI 客户端（Cursor / Trae / Claude Code / 自定义 Agent）通过标准 MCP 协议接入本机，由本机通过 **SSH / SFTP 远程登录目标 Linux 主机执行 Shell 操作**；同时内置 **Admin 后台管理台**，支持管理员分配账号、RBAC 角色权限、目标主机资产、MCP 访问密钥、主机级操作权限、IP 白名单与命令安全策略，并完整留存双审计日志。

实现优先级依次为：**安全性 > 正确性 > 可观测性（审计） > 可维护性 > 性能 > 扩展性**。绝不为图方便牺牲安全边界或绕过鉴权/审计。

---

## 2. 修改代码前必读

按改动类型先读对应规范文档，再动代码：

- `README.md`：产品范围、当前能力与真实边界
- `doc/ARCHITECTURE.md`：系统架构、双层权限模型、数据库 ER 与 SSH 威胁模型
- `doc/BACKEND_DEV_SPEC.md`：Go 后端目录边界、REST API、GORM/PG、MCP 协议与 SSH 开发规范
- `doc/FRONTEND_DEV_SPEC.md`：Svelte 5 前端架构、Runes 语法、API 封装与设计规范
- `doc/PACKAGING_RELEASE.md`：Linux 静态二进制打包、systemd 部署、Docker/Caddy 与 CI/CD 发版规范
- `.ide_mcp_rules.md`：AI 客户端调用本服务 MCP 工具的行为规范

---

## 3. 技术栈与常用命令

| 层级 | 技术选型 |
|---|---|
| 后端语言与框架 | Go 1.22+ · Gin · GORM（PostgreSQL）· Viper · `golang.org/x/crypto/ssh` · `github.com/pkg/sftp` · `golang-jwt/v5` |
| 管理数据库 | PostgreSQL 14+（启动自动迁移 `internal/migrations/` + 基线脚本 `sql/init.sql`） |
| MCP 协议 | 自研统一 `ToolRegistry` + JSON-RPC 2.0，单端口同时支持 **Streamable HTTP (`POST /mcp`)**、**SSE (`GET /mcp/sse` + `POST /mcp/message`)**、**简化 HTTP (`GET /mcp/tools` / `POST /mcp/call`)** |
| 前端管理台 | Vite 8 · Svelte 5（**强制 runes 模式**）· `@lucide/svelte` · 纯 CSS 自定义属性暗/亮双主题 |
| 打包与部署 | 单二进制 + `web/dist` 静态托管 · Linux 静态交叉编译 (`CGO_ENABLED=0`) + systemd · Docker 多阶段构建 (`Dockerfile` / `DockerfileLocal`) · Caddy 反代 |

常用命令（Windows 推荐直接用 PowerShell 脚本或对应命令）：

```bash
# 0. 零依赖本地开发（自动拉起嵌入式 PostgreSQL，无需 Docker 与外部数据库）
go run ./cmd/devserver            # 或 bash script/dev.sh / .\script\dev.ps1

# 1. 本地配置与启动（必须先有 configs/config.yaml 与可用 PostgreSQL）
cp configs/config.yaml.sample configs/config.yaml   # Windows: Copy-Item configs\config.yaml.sample configs\config.yaml
cd web && npm install && npm run build && cd ..
go run ./cmd/server

# 2. 前端开发联调（Vite 代理 /api、/mcp、/health 到 127.0.0.1:8080）
cd web && npm run dev
cd web && npm run build

# 3. 后端校验（每次改动必跑）
go vet ./...
go test -v ./...

# 4. Linux 静态打包与 Docker
make build-linux VERSION=0.1.0
make package-linux VERSION=0.1.0
make docker-up
```

配置文件默认读取 `configs/config.yaml`，支持通过 `CONFIG_PATH` 指定路径，或通过 `SHELL_MCP_` 前缀环境变量覆盖配置项。

> `cmd/devserver` 是**仅用于本地调试**的入口：使用固定开发密钥 + 嵌入式 PostgreSQL（数据落在 `data/dev-pg/`，已 gitignore）。新增后端能力时请同时确认它在 `cmd/server`（生产入口）下同样成立；`internal/app` 是两者共用的唯一装配层，禁止在任一 `main` 里复制路由或服务装配逻辑。

---

## 4. 目录分层与改动定位地图

改动前先确定所在层，**严禁跨层反向依赖**：

```text
cmd/
├── server/main.go          # 生产服务入口：配置加载、内存限制、日志、信号处理，委托 internal/app 启动
├── devserver/main.go       # 本地开发入口：嵌入式 PostgreSQL + 固定开发配置，委托 internal/app 启动
└── admin-tool/main.go      # 运维 CLI：init-db / reset-password
configs/
└── config.yaml.sample      # 配置模板（新增配置项必须同步更新本文件与 internal/config/config.go）
sql/
└── init.sql                # PostgreSQL 完整基线 DDL 与默认 RBAC 数据
internal/
├── app/                    # ★ 唯一服务装配层：路由注册、依赖注入、web/dist 托管、优雅退出
├── config/                 # Viper 配置结构、默认值与校验、Version 注入变量
├── database/               # PostgreSQL GORM 连接池单例
├── models/                 # GORM 数据模型（每表显式 TableName()，敏感字段 json:"-"）
├── migrations/             # 启动自动建表与默认角色/权限/管理员初始化（幂等）
├── middleware/             # AuthMiddleware(JWT+Session+TokenVersion)、RequirePermission(RBAC)、CORS、Logger脱敏
├── utils/                  # 统一 Response、bcrypt、AES-256-GCM 凭据加解密、AccessKey 生成与 SHA-256、JWT
├── security/               # IP/CIDR 白名单提取与校验、Shell 命令安全审查、SFTP 路径防穿越、输出敏感信息脱敏
├── sshclient/              # SSH 拨号认证、超时执行与输出截断、SFTP 读写、SSH 空闲连接池
├── mcp/                    # 统一 ToolRegistry、绑定 AccessKey 的 SessionManager、工具定义、三协议 HTTP/SSE 入口
├── services/               # 核心业务逻辑层（Auth/User/RBAC/Host/AccessKey/Permission/SSHExec/Audit/AIConfig）
└── handlers/               # 后台管理 REST API 层（共享 AppContext 依赖注入）
web/
├── src/
│   ├── App.svelte          # 应用根布局与视图调度
│   ├── app.css             # 暗/亮双主题 CSS 自定义属性设计系统
│   ├── lib/                # api.js（统一请求封装）、format.js、stores/app.svelte.js（runes 全局状态）
│   ├── components/         # 复用 UI 组件（Sidebar/Topbar/Modal/Toast/Pagination/StatusBadge 等）
│   └── pages/              # 业务页面（Dashboard/Hosts/Users/Roles/AccessKeys/Permissions/Audit/AI/Login）
doc/                        # 架构说明、前后端开发规范、打包发布规范
script/                     # dev / start / build-linux / install-linux / dockerbuild / redeploy / release / test-api
deploy/                     # Linux systemd 服务单元模板
caddy/                      # Caddy 反代配置模板（适配 MCP SSE 与 Streamable HTTP）
```

---

## 5. 核心架构铁律（AI 写代码必须遵守）

### 5.1 新增或修改 MCP 工具：单点注册，禁止双分发链
- **所有 MCP 工具必须且只能在 `internal/mcp/tools.go` 中通过 `ToolRegistry.Register(...)` 注册一次**。
- 禁止在 Streamable HTTP、SSE 与简化 HTTP 三个入口中各写一套 `if/elif` 分发逻辑——三套入口必须共用 `ToolRegistry.Call()`。
- 每个工具必须声明 `ToolRequirement`（`RequiresHost` / `RequiresExec` / `RequiresSFTPRead` / `RequiresSFTPWrite` / `ReadOnlyAllowed`），确保 `tools/list` 能按当前密钥授权动态过滤，`tools/call` 能二次校验主机权限。
- 工具入参必须经过类型安全解析与边界校验；业务失败返回 `isError: true` 的 MCP 文本内容，不要吞错。

### 5.2 MCP / SSH 受保护执行链的固定顺序
任何涉及目标 Linux 主机操作的路径，**必须按以下固定顺序执行，禁止新增绕过任一环节的端点或内部快捷路径**：

```text
Header 访问密钥校验（X-Access-Key / Authorization: Bearer）
  → 密钥状态与过期检查（SHA-256 哈希匹配）
  → 真实客户端 IP 提取与 CIDR 白名单校验（security.CheckIPAllowed）
  → 目标主机存在性、启用状态与 host_permissions 授权校验
  → 操作档位与细粒度开关校验（read_only / restricted_exec / full_exec、allow_exec / allow_sftp_* / allow_dangerous）
  → Shell 命令安全审查与 SFTP 路径穿越防护（security.AssessCommand / ValidateRemotePath）
  → SSH 超时执行与输出大小截断（sshclient.ExecCommand）
  → 输出敏感信息脱敏（security.MaskSensitiveOutput）
  → 写入 audit_logs 执行审计日志（成功/失败/拦截均须记录，且写审计失败不得阻断主业务）
```

### 5.3 双层权限模型边界
- **后台管理面（`/api/*`）**：走 `AuthMiddleware()`（JWT + `user_sessions` 吊销检查 + 实时查库 `status == 1` 与 `token_version`）+ `RequirePermission("<module>:<action>")`。
- **MCP 运行态（`/mcp*`）**：走 `X-Access-Key` / `Bearer` + IP 白名单 + `access_keys × ssh_hosts → host_permissions`。
- 管理端接口前缀统一使用 `/api/*`，MCP 端点统一使用 `/mcp*`，两者都**严禁**进入 `web/dist/index.html` 的 SPA 兜底路由。

### 5.4 凭据加密与数据库迁移
- SSH 密码、SSH 私钥、私钥口令、内置 LLM API Key **必须**经 `utils.EncryptSecret`（AES-256-GCM）加密后落库；列表/详情接口只返回 `has_password` / `has_private_key` / `has_api_key` 布尔值，**永不回显密文或明文**。
- MCP 访问密钥明文仅在创建与轮换接口返回一次，数据库只存 `key_prefix` 与 `key_hash`（SHA-256）。
- 后台变更操作写入 `system_logs` 时，`details` 严禁包含密码、私钥、明文密钥或 `master_key`。
- 修改任何数据模型时，必须**同步更新三处**：`internal/models/`、`internal/migrations/migrate.go`、以及 `sql/init.sql`（若涉及结构变更需补充增量迁移说明）。

### 5.5 前端 Svelte 5 规范边界
- 新代码**必须使用 Svelte 5 Runes**（`$state`、`$derived`、`$props`、`onclick`），禁止新增旧式 `export let`、`$:`、`on:click` 或已弃用的 `lucide-svelte`（统一用 `@lucide/svelte`）。
- 前端所有请求统一走 `web/src/lib/api.js`，禁止组件内裸写 `fetch`。
- 前端菜单/按钮的 `hasPermission()` 仅用于体验收敛，**后端中间件才是安全最终防线**。

---

## 6. 安全红线（绝对禁止违反）

1. **严禁将真实密钥或本地配置提交入库**：`configs/config.yaml`、`.env`、真实 SSH 私钥、真实数据库密码、JWT secret、`master_key` 永不提交 Git。
2. **严禁在任何日志、审计记录、错误响应或 MCP SSE 握手 URL 中输出明文密码、明文私钥、明文 AccessKey 或 `master_key`**。
3. **严禁在异步/公共路径中明文缓存或绕过 SSH 命令安全审查（`security.AssessCommand`）**，也不得在默认 `full_exec` 下自动放开高危命令（必须显式 `allow_dangerous=true`）。
4. **修改 `security.master_key` 或 `security.jwt_secret` 会破坏存量加密凭据与已签发会话**——涉及相关配置或加密逻辑改动时，必须明确提示风险与迁移方案。
5. **禁止在后台允许删除当前登录管理员自身或默认系统管理员 `admin` / 内置系统角色 `admin`**。

---

## 7. Shell / SSH 领域变更核查清单

涉及 SSH 连接、命令执行、SFTP、安全策略或权限模型的改动，提交前必须逐项核对：

1. 命令执行是否设置了明确超时上限（不会挂起耗尽 goroutine / SSH session）？
2. `workdir` 拼接是否做了单引号转义，防止工作目录注入？
3. SFTP 路径是否经过 `path.Clean` 与 `ValidateRemotePath`，不存在 `../` 路径穿越？
4. stdout / stderr 是否有字节上限截断，避免大输出撑爆内存或 LLM 上下文？
5. SSH 连接池在命令超时或连接异常后是否会主动关闭并 `Invalidate`，防止复用坏连接？
6. 命令输出是否经过 `MaskSensitiveOutput` 脱敏后才返回给 AI 客户端并写入 `audit_logs`？
7. 目标主机被删除时，历史 `audit_logs` 是否保留（`ON DELETE SET NULL`），而关联 `host_permissions` 是否级联清理（`ON DELETE CASCADE`）？
8. `read_only`、`restricted_exec`、`full_exec`、`allow_exec`、`allow_sftp_read`、`allow_sftp_write`、`allow_dangerous`、`risk_check_enabled` 各自独立生效且有单测覆盖？

---

## 8. 提交前强制验证清单

每次修改完成后，至少执行与改动范围匹配的校验并确认零报错、零新增告警：

```bash
# 后端改动必须执行
go vet ./...
go test -v ./...
go build ./cmd/server && go build ./cmd/admin-tool   # 或构建到 tmp/ 后清理

# 前端改动必须执行
cd web && npm run build                               # 确认零告警构建成功且产物同步到 web/dist

# 打包脚本改动必须执行
# Windows: .\script\build-linux.ps1 -Version dev
# Linux:   bash script/build-linux.sh dev
```

---

## 9. 文档速查

| 想了解 | 看这里 |
|---|---|
| 整体架构、权限模型与数据库 ER 图 | `doc/ARCHITECTURE.md` |
| Go 后端编码、REST API、MCP 与 SSH 规范 | `doc/BACKEND_DEV_SPEC.md` |
| Svelte 5 前端编码、Runes 与 UI 规范 | `doc/FRONTEND_DEV_SPEC.md` |
| Linux 打包、systemd、Docker/Caddy 与 CI/CD 发版 | `doc/PACKAGING_RELEASE.md` |
| AI IDE / Agent 调用 MCP 工具的行为规范 | `.ide_mcp_rules.md` |
