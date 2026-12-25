# Go 后端开发规范（`doc/BACKEND_DEV_SPEC.md`）

本文档约定 **Shell MCP Server** Go 后端的目录边界、编码风格、REST API 契约、数据库操作、MCP 协议、SSH 执行与测试标准。所有新增或重构的后端代码必须严格遵守本规范。

---

## 1. 目录分层与单向依赖原则

后端代码位于 `cmd/` 与 `internal/` 下，严格遵循单向依赖，禁止循环引用：

```text
cmd/server, cmd/admin-tool
        │
        ▼
internal/handlers  ──────────────► internal/mcp
        │                              │
        └──────────────┬───────────────┘
                       ▼
              internal/services
                       │
         ┌─────────────┼─────────────┐
         ▼             ▼             ▼
internal/models  internal/security  internal/sshclient
         │                               │
         └──────────────┬────────────────┘
                        ▼
    internal/config · internal/database · internal/utils · internal/middleware
```

各层职责边界：

| 包路径 | 职责边界 | 禁止事项 |
|---|---|---|
| `cmd/server` | 启动引导、配置加载、日志初始化、依赖装配、路由注册、优雅退出 | 禁止写业务逻辑或直接写 SQL |
| `internal/handlers` | 后台 REST API 参数绑定、鉴权上下文读取、调用 `services`、统一响应封装 | 禁止直接操作 GORM `db` 执行业务查询 |
| `internal/mcp` | MCP 三协议入口（Streamable HTTP / SSE / 简化 HTTP）、统一 `ToolRegistry`、会话管理、工具参数适配 | 禁止在三套协议里各自复制分发逻辑 |
| `internal/services` | 核心业务逻辑、事务编排、安全校验链组装、审计日志写入 | 禁止依赖 `gin.Context` 或 HTTP 状态码 |
| `internal/security` | IP/CIDR 白名单校验、Shell 命令安全策略审查、SFTP 路径防穿越、输出脱敏 | 保持纯函数优先，便于单元测试 |
| `internal/sshclient` | SSH 拨号与认证、远程命令超时执行与截断、SFTP 读写、SSH 连接池 | 禁止记录明文密码/私钥到日志 |
| `internal/models` | GORM 数据模型、自定义 JSONB 类型（`StringList` / `JSONMap`）、脱敏视图结构体 | 敏感字段必须加 `json:"-"` |
| `internal/migrations` | 幂等自动迁移建表与默认 RBAC / 管理员 / 安全规则初始化 | 禁止破坏存量业务数据的破坏性删表 |
| `internal/middleware` | JWT + Session + TokenVersion 鉴权、RBAC 权限点校验、CORS、请求日志脱敏 | 禁止在中间件中吞掉错误继续 `c.Next()` |
| `internal/utils` | 统一 `Response`/分页结构、bcrypt、AES-256-GCM、AccessKey、JWT 工具 | 无业务状态，保持无副作用纯工具库 |

---

## 2. 命名、代码风格与错误处理规范

1. **语言与注释**：
   - 业务注释、日志输出、返回给用户的错误提示统一使用**简洁准确的中文**。
   - 仅在“为什么这么写不显然”（如安全边界、超时约束、加密格式、脱敏规则）时写精简注释，不写逐行复述代码的废话注释。
2. **命名约定**：
   - 文件名：`snake_case.go`，测试文件 `*_test.go`。
   - 结构体与接口：`PascalCase`，构造函数统一命名 `NewXxx(...)`。
   - Handler 命名：`XxxHandler`，持有 `*AppContext` 依赖注入。
   - Service 命名：`XxxService`，持有 `*gorm.DB` 或其他 Service 依赖。
3. **错误处理**：
   - 底层错误必须用 `fmt.Errorf("操作说明: %w", err)` 保留错误链。
   - 禁止在业务代码中出现裸 `panic`；仅启动初始化阶段（`main.go`）允许 `log.Fatalf`。
   - 面向前端返回的错误信息清晰可执行，**严禁**把内部 SQL 语句、数据库 DSN、密码、私钥或内部堆栈拼入 HTTP 响应。
4. **Context 与超时**：
   - 任何涉及网络 I/O（SSH 连接、命令执行、外部 LLM 调用、流式 SSE）的函数必须支持超时控制，禁止无超时阻塞调用。
   - `ExecShell` 单次执行超时不得超过 `ssh.max_exec_timeout_seconds` 上限配置。
5. **日志规范**：
   - 统一使用标准库 `log`（启动已配置 `io.MultiWriter(os.Stdout, 文件)`），格式包含模块前缀如 `[AuditLog]`、`[HTTP]`。
   - **严禁在日志中打印** SSH 密码、私钥内容、明文 AccessKey、JWT 原文、`master_key` 或 `jwt_secret`。

---

## 3. 管理后台 REST API 规范（`/api/*`）

### 3.1 路径与方法约定
- 全部后台管理接口统一挂载在 `/api` 前缀下（与 `/mcp`、SPA 路由完全隔离）。
- 资源路径使用小写复数名词：`/api/users`、`/api/roles`、`/api/hosts`、`/api/access-keys`、`/api/host-permissions`、`/api/audit/logs`。
- 动作用 POST 子路径表达：`POST /api/users/:id/reset-password`、`POST /api/access-keys/:id/rotate`、`POST /api/hosts/:id/test`。

### 3.2 统一响应格式（`internal/utils/response.go`）

成功响应（HTTP 200）：
```json
{
  "code": 200,
  "message": "success",
  "data": {},
  "timestamp": 1730000000
}
```

分页列表 `data` 固定结构：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "data": [],
    "total": 100,
    "page": 1,
    "page_size": 20
  },
  "timestamp": 1730000000
}
```

错误响应约定：
- `400 Bad Request`（`utils.BadRequest`）：参数缺失、格式错误或业务前置条件不满足。
- `401 Unauthorized`（`utils.Unauthorized`）：缺少 Token、Token 过期、会话已吊销、账号被禁用或 `token_version` 已变更。
- `403 Forbidden`（`utils.Forbidden` / `utils.ErrorWithHTTPStatus(..., 403, ...)`）：缺少 RBAC 权限点。
- `404 Not Found`（`utils.NotFound`）：资源不存在。
- `500 Internal Server Error`（`utils.InternalServerError`）：服务端内部异常。

### 3.3 参数校验与输入边界
- 请求体使用独立 DTO 结构体 + Gin `binding:"required,..."` 标签校验。
- 路径参数 `:id` 统一经 `strconv.ParseUint(..., 10, 64)` 校验，拒绝非法数字。
- 分页参数 `page` 默认 1、`page_size` 默认 20 且上限 200，防止全表拉取。

---

## 4. 认证、RBAC 与密码/密钥安全规范

### 4.1 后台 JWT + 会话吊销机制
1. 密码存储：使用 `bcrypt`（`utils.HashPassword` / `utils.VerifyPassword`），禁止 MD5/SHA1 或明文存储。
2. 登录成功：签发 HS256 JWT（含 `user_id`、`username`、`role_code`、`token_version`、`jti`），并同步写入 `user_sessions` 表。
3. 登出操作：将当前 `jti` 对应 `user_sessions.revoked = true`，使已登出 Token 立即失效。
4. 修改密码 / 重置密码 / 禁用账号 / 变更角色：执行 `token_version = token_version + 1` 并吊销该用户全部 `user_sessions`，确保旧令牌立刻失效。
5. 中间件实时校验：`AuthMiddleware()` 每次请求解析 JWT 后，必须检查 `user_sessions.revoked == false`、数据库用户 `status == 1` 且 `user.TokenVersion == claims.TokenVersion`。

### 4.2 RBAC 权限点命名规范
- 权限点编码统一采用 `<module>:<action>` 小写冒号格式，例如：
  - `dashboard:view`
  - `host:read` / `host:write`
  - `user:read` / `user:write`
  - `role:read` / `role:write`
  - `key:read` / `key:write`
  - `permission:read` / `permission:write`
  - `audit:read`
  - `ai:read` / `ai:write`
- 新增后台管理接口时，**必须**在 `cmd/server/main.go` 路由注册时挂载 `middleware.RequirePermission("<module>:<action>")`。
- 管理员（`role_code == "admin"`）拥有全部权限，但在代码中仍应显式声明所需权限点以保持路由可读性。

### 4.3 凭据加密规范（AES-256-GCM）
- SSH 密码、SSH 私钥、私钥口令、内置 AI API Key 等敏感凭据统一调用 `utils.EncryptSecret(plain, masterKey)` 加密为 `v1:<base64(nonce|ciphertext)>` 落库。
- 列表和详情接口返回 DTO（`SSHHostView`、`AIConfigView`）仅包含 `has_password` / `has_private_key` / `has_api_key`，**绝不返回密文字段**。
- 更新已有主机或 AI 配置时，若请求体中密码/私钥字段为空字符串，表示“保持原密文不变”，避免前端编辑其他字段时意外清空凭据。

---

## 5. PostgreSQL 与 GORM 开发规范

1. **命名约定**：
   - 表名：小写复数 `snake_case`，每个模型必须显式实现 `TableName() string`。
   - 索引与约束命名：唯一索引 `uk_<表>_<字段>`、普通索引 `idx_<表>_<字段>`、检查约束 `ck_<表>_<字段>`。
2. **时间与软删除**：
   - 全局使用 `NowFunc: time.Now().Local()`（配合 `TimeZone=Asia/Shanghai`）。
   - 主数据/配置表使用 `gorm.DeletedAt` 软删除并标记 `json:"-"`；日志表（`audit_logs`、`system_logs`）不做软删除，仅有 `created_at`。
3. **外键删除语义（必须严格区分）**：
   - 配置/授权/从属关系表（如 `host_permissions`、`ip_whitelists`、`access_key_users`、`role_permissions`、`user_sessions`）：主记录删除时使用 **`ON DELETE CASCADE`** 或在事务内显式清理，杜绝孤儿记录。
   - 审计日志表（`audit_logs`、`system_logs`）：`access_key_id`、`host_id`、`user_id` 必须使用 **`ON DELETE SET NULL`**，同时保留 `host_name`、`key_prefix`、`username` 冗余快照字段，确保资产删除后历史审计依然完整可追溯。
4. **JSONB 列类型**：
   - PostgreSQL `JSONB` 统一使用 `models.StringList` 或 `models.JSONMap`，两者均实现 `sql.Scanner` 与 `driver.Valuer` 且 `Value()` 返回 `string`（兼容 `pgx` / `pgdriver`）。
5. **模型改动同步规则**：
   - 新增或修改表结构时，必须同步更新：`internal/models/*.go`、`internal/migrations/migrate.go`、`sql/init.sql`。

---

## 6. MCP 协议与工具开发规范

### 6.1 三入口共享单一注册中心
系统在 `internal/mcp/server.go` 暴露三套 MCP 访问方式，共享同一个 `*ToolRegistry` 和安全执行链：

| 入口 | 路径 | 适用场景 |
|---|---|---|
| Streamable HTTP | `POST /mcp` | 新版 MCP 客户端（推荐，返回 `Mcp-Session-Id` 响应头） |
| 标准 SSE | `GET /mcp/sse` + `POST /mcp/message`（及 `POST /mcp/sse`） | Cursor / Trae / 传统 MCP SSE 客户端 |
| 简化 HTTP | `GET /mcp/tools` + `POST /mcp/call` | 命令行排障、脚本集成与快速测试 |

### 6.2 新增 MCP 工具的标准步骤
1. 在 `internal/mcp/tools.go` 中通过 `registry.Register(RegisteredTool{...})` 注册工具名称、中文描述、标准 JSON Schema `inputSchema`、`ToolRequirement` 与 `ToolHandler`。
2. 业务逻辑下沉至 `internal/services/`，保持 `ToolHandler` 薄而清晰（仅负责参数提取、类型转换与调用 Service）。
3. 若引入新的能力类型（如新增系统信息采集），在 `listToolsForCaller()` 中补齐对应权限过滤规则，避免无权限密钥在 `tools/list` 看到不可调用的工具。
4. 同步更新 `README.md` 与 `.ide_mcp_rules.md` 的工具速查表。

### 6.3 会话与协议安全约束
- **密钥仅从 Header 提取**：统一支持 `X-Access-Key` 与 `Authorization: Bearer <key>`，严禁从 URL Query 参数读取密钥，也严禁把密钥拼入 SSE `endpoint` URL。
- **会话绑定 AccessKey**：`SessionManager` 必须将每个 `session_id` 绑定到签发时的 `AccessKeyID`，其他密钥携带该 `session_id` 请求必须返回 `403` 拒绝。
- **业务错误返回规范**：工具执行遇到权限拒绝、命令拦截或 SSH 执行失败时，返回 `{ "content": [{"type": "text", "text": "Error: ..."}], "isError": true }`，便于 AI 模型直接理解并停止无效重试。

---

## 7. SSH 远程执行与安全控制规范

1. **纯 Go 实现**：SSH 使用 `golang.org/x/crypto/ssh`，SFTP 使用 `github.com/pkg/sftp`，保持 `CGO_ENABLED=0` 静态可编译。
2. **防命令注入与路径穿越**：
   - `workdir` 传入 Shell 拼接前必须经过 `quoteShellArg` 单引号转义。
   - SFTP 读写路径必须经过 `security.ValidateRemotePath`（要求绝对路径 + `path.Clean` + 目录前缀白名单校验），禁止 `../` 越界访问。
3. **命令安全审查顺序（`security.AssessCommand`）**：
   - 校验 `permission_level`（`read_only` 仅放行只读探测命令；`restricted_exec` / `full_exec` 须结合 `allow_exec`）。
   - 校验主机级 `command_denylist` 与 `command_allowlist`。
   - 在 `risk_check_enabled == true` 时，执行内置高危模式检测（`rm -rf /`、`mkfs`、`dd of=/dev/`、fork 炸弹、关机重启、反弹 Shell 等）与数据库 `global_security_rules` 规则；除非 `full_exec` 且显式开启 `allow_dangerous == true`，否则强制拦截。
4. **输出截断与脱敏**：
   - stdout 与 stderr 必须通过 `limitedBuffer` 按 `ssh.max_output_bytes` 截断，防止恶意命令或大日志撑爆内存。
   - 返回给 MCP 客户端与写入 `audit_logs` 前，必须经 `security.MaskSensitiveOutput` 脱敏。
5. **连接池生命周期**：
   - 正常执行完的健康连接归还 `sshclient.Pool`；命令超时、SSH 通道异常或修改主机凭据时必须主动 `Close()` / `Invalidate(hostID)`。

---

## 8. 单元测试与验证规范

1. **测试要求**：
   - `internal/utils`、`internal/security`、`internal/mcp`、`internal/config` 等核心安全与协议包必须保持高覆盖单元测试。
   - 新增安全规则、命令拦截模式、IP/CIDR 校验或路径校验逻辑时，必须在 `*_test.go` 中补充正例与反例（绕过尝试）用例。
   - 依赖真实 PostgreSQL 或真实 SSH 服务的集成测试应通过环境变量（如 `SHELL_MCP_TEST_PG_DSN`、`SHELL_MCP_TEST_SSH_HOST`）开关控制，未设置时 `t.Skip`，禁止在测试中破坏非测试数据库。
2. **提交前必跑命令**：

```bash
go vet ./...
go test -v ./...
go build ./cmd/server && go build ./cmd/admin-tool
```
