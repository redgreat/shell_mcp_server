# 系统架构与安全模型设计（`doc/ARCHITECTURE.md`）

本文档说明 **Shell MCP Server** 的整体系统拓扑、控制面与数据面边界、双层权限模型、PostgreSQL 数据模型以及面向 SSH/Shell 运维场景的威胁防线。

---

## 1. 系统定位与整体拓扑

Shell MCP Server 部署在一台受控的 **Linux 管理机** 上，作为组织内部 AI 编码/运维客户端与多台 **目标 Linux 业务主机** 之间的统一安全代理网关：

```mermaid
flowchart LR
    subgraph AIClients["AI 客户端 (IDE / Agent)"]
        IDE1["Cursor / Trae / Claude Code"]
        IDE2["自定义运维 Agent / 脚本"]
    end

    subgraph Admins["管理员与运维人员"]
        Browser["Web 管理台 (Svelte 5)"]
    end

    subgraph LinuxMgr["Linux 管理机 (运行 shell_mcp_server)"]
        direction TB
        HTTP["单端口 HTTP 服务 (:8080)\n/mcp (Streamable HTTP & SSE)\n/api/* (Admin REST API)\n/ (SPA web/dist)"]
        Guard["安全与权限引擎\nAccessKey · IP白名单 · RBAC\nCommandGuard · OutputMasker"]
        MCP["MCP 统一注册中心\nToolRegistry & SessionManager"]
        SSHPool["SSH 执行引擎\nsshclient.Pool + SFTP"]
        PG[("PostgreSQL 管理库\n账号/RBAC/加密凭据/审计")]

        HTTP --> Guard
        HTTP --> MCP
        MCP --> Guard
        Guard --> PG
        MCP --> SSHPool
    end

    subgraph Targets["目标 Linux 主机群"]
        H1["prod-app-01\n(SSH :22)"]
        H2["prod-db-02\n(SSH :22)"]
        H3["staging-web-01\n(SSH :22)"]
    end

    IDE1 -->|"X-Access-Key / Bearer"| HTTP
    IDE2 -->|"X-Access-Key / Bearer"| HTTP
    Browser -->|"JWT Bearer"| HTTP
    SSHPool -->|"SSH / SFTP (加密凭据)"| H1
    SSHPool -->|"SSH / SFTP (加密凭据)"| H2
    SSHPool -->|"SSH / SFTP (加密凭据)"| H3
```

**核心架构优势**：
1. **凭据零暴露给 AI**：目标 Linux 机器的 SSH 密码与私钥以 AES-256-GCM 密文存放在 PostgreSQL 中，外部 AI 客户端仅持有由管理员签发的 MCP 访问密钥，可随时禁用、轮换或绑定 IP 白名单。
2. **单进程单端口同源**：同一个 Go 进程（默认 `:8080`）同时承载 `/mcp*`、`/api/*`、`/health` 与 `web/dist` 前端静态资源，运维部署极简。
3. **控制面与数据面解耦**：后台管理 REST API（`/api/*`）与 MCP 运行态（`/mcp*`）各自采用独立的认证体系，互不越权。

---

## 2. 控制面与数据面职责划分

| 平面 | 入口前缀 | 使用方 | 认证机制 | 核心职责 |
|---|---|---|---|---|
| **控制面（Admin Plane）** | `/api/*` | 管理员、运维工程师、审计员 | JWT（HS256）+ `user_sessions` 吊销 + `token_version` | 账号管理、RBAC 角色权限分配、SSH 主机资产管理、MCP 访问密钥签发与轮换、主机级授权与全局安全策略、审计日志查询、可选 AI 配置 |
| **数据面 / 执行面（MCP Plane）** | `/mcp`、`/mcp/sse`、`/mcp/message`、`/mcp/tools`、`/mcp/call` | AI IDE、编码/运维智能体、自动化脚本 | `X-Access-Key` 或 `Authorization: Bearer`（SHA-256 校验）+ IP/CIDR 白名单 | 动态过滤可见工具、校验主机权限与 Shell 命令风险、通过 SSH/SFTP 执行远程操作、输出脱敏、写入执行审计 |

---

## 3. 双层权限模型设计

为同时满足「后台人员分工管理」与「AI 客户端最小权限执行」两项诉求，系统设计了**双层权限模型**：

### 第一层：后台管理面 RBAC（谁能管理后台什么资源）
- 核心表：`users`、`roles`、`permissions`、`role_permissions`、`user_sessions`。
- 内置 4 个开箱即用的角色：
  - `admin`（系统管理员）：拥有全部权限点。
  - `operator`（运维工程师）：管理主机、密钥、主机授权，查看账号与审计日志。
  - `auditor`（安全审计员）：只读查看主机、授权配置与全部审计日志。
  - `user`（普通成员）：管理个人归属的访问密钥，查看被授权主机与关联审计。
- 管理员可在后台新建自定义角色并自由勾选 14 个细粒度权限点（`dashboard:view`、`host:*`、`user:*`、`role:*`、`key:*`、`permission:*`、`audit:read`、`ai:*`）。

### 第二层：MCP 运行态资源授权（哪个 AI 密钥能对哪台主机做什么操作）
- 核心表：`access_keys`、`ip_whitelists`、`host_permissions`、`global_security_rules`。
- 授权关系链路：

```text
后台账号 (users) ──归属/协作──► MCP 访问密钥 (access_keys)
                                    │
                   ┌────────────────┴────────────────┐
                   ▼                                 ▼
          IP/CIDR 白名单 (0..N 条)        主机授权表 (host_permissions) ◄── 目标 SSH 主机 (ssh_hosts)
                                                     │
                                      ┌──────────────┼──────────────┐
                                      ▼              ▼              ▼
                                 权限档位         细粒度开关       范围限制
                        • read_only          • allow_exec      • command_allowlist
                        • restricted_exec    • allow_sftp_read • command_denylist
                        • full_exec          • allow_sftp_write• allowed_paths
                                             • allow_dangerous • max_timeout_sec
```

三档主机权限语义：
- **`read_only`（只读探测）**：仅允许白名单内的只读探测类命令（`uname`、`df`、`free`、`ps`、`systemctl status`、`docker ps`、`cat` 等），禁止写文件与变更类命令。
- **`restricted_exec`（受限执行）**：需开启 `allow_exec=true` 方可执行普通命令；若配置了 `command_allowlist` 则仅允许前缀命中命令，始终受黑名单与内置高危拦截保护。
- **`full_exec`（完整执行）**：允许常规运维变更与脚本执行，但仍默认受高危命令拦截保护；仅当显式开启 `allow_dangerous=true` 且密钥开启 `risk_check_enabled=true` 时才放行高危命令。

---

## 4. 数据库 ER 关系概览

```mermaid
erDiagram
    users ||--o{ user_sessions : "登录会话"
    users ||--o{ access_keys : "归属创建"
    users ||--o{ access_key_users : "协作关联"
    roles ||--o{ role_permissions : "绑定"
    permissions ||--o{ role_permissions : "包含"

    ssh_hosts ||--o{ host_permissions : "被授权"
    access_keys ||--o{ host_permissions : "获得授权"
    access_keys ||--o{ ip_whitelists : "IP限制"
    access_keys ||--o{ access_key_users : "可见范围"

    access_keys ||--o{ audit_logs : "产生执行审计(SET NULL保留)"
    ssh_hosts ||--o{ audit_logs : "目标主机(SET NULL保留)"
    users ||--o{ system_logs : "后台操作审计(SET NULL保留)"
```

完整字段定义、索引、CHECK 约束与中文注释见基线脚本 [`sql/init.sql`](../sql/init.sql)。

---

## 5. MCP 协议支持矩阵与工具规划

所有 MCP 传输协议共享同一 `ToolRegistry`：

| 协议入口 | 路径 | 协议版本 | 说明 |
|---|---|---|---|
| Streamable HTTP | `POST /mcp` | `2025-03-26` / `2025-06-18` / `2024-11-05` | 现代 MCP 标准，支持单条/批量 JSON-RPC 与 `Mcp-Session-Id` |
| 传统 SSE | `GET /mcp/sse` + `POST /mcp/message` | `2024-11-05` | 长连接推送消息与 15s keepalive 心跳，兼容 Cursor / Trae |
| 简化 HTTP | `GET /mcp/tools`、`POST /mcp/call` | HTTP JSON | 便于脚本调试、健康检查与自动化测试 |

内置 MCP 工具集：

| 工具名 | 能力要求 | 功能说明 |
|---|---|---|
| `list_hosts` | 有效密钥 | 列出当前密钥获授权的所有目标主机与权限档位 |
| `get_host_info` | 主机已授权 | 查看单台目标主机配置（不含凭据）与授权策略 |
| `check_host_health` | 主机已授权 | 发起 SSH 探活，返回主机名、内核版本与握手耗时 |
| `exec_shell` | 主机已授权 + 命令策略通过 | 通过 SSH 执行非交互式 Shell 命令，返回退出码与脱敏输出 |
| `read_remote_file` | `allow_sftp_read=true` | 通过 SFTP 读取允许目录前缀内的远程文本文件 |
| `write_remote_file` | `allow_sftp_write=true` | 通过 SFTP 写入允许目录前缀内的远程文本文件 |
| `get_recent_audit_logs` | 有效密钥 | 查询当前密钥近期执行与拦截审计记录 |

---

## 6. SSH / Shell 威胁模型与纵深防线

| 潜在威胁 | 纵深防御措施 | 实现位置 |
|---|---|---|
| 目标主机凭据泄露 | SSH 密码与私钥经 AES-256-GCM 加密落库，API/MCP 均不回显明文 | `internal/utils/crypto.go`、`internal/models/ssh_host.go` |
| 访问密钥泄露或跨会话劫持 | 库内仅存 SHA-256 哈希；支持 IP/CIDR 白名单；Session 强绑定 `AccessKeyID`；支持一键禁用与轮换 | `internal/services/access_key_service.go`、`internal/mcp/session.go` |
| 恶意或误操作破坏目标机 | 内置高危命令正则拦截 + 全局安全策略表 + 主机级命令白/黑名单 + `read_only` 档位 + 显式 `allow_dangerous` | `internal/security/command_guard.go` |
| Shell 参数注入 / 路径穿越 | `workdir` 单引号转义；SFTP 路径绝对路径校验 + `path.Clean` + 目录前缀白名单 | `internal/sshclient/client.go`、`internal/security/command_guard.go` |
| 命令挂起或大输出耗尽内存 | 强制命令超时上限 (`max_exec_timeout_seconds`) + `limitedBuffer` 字节截断 (`max_output_bytes`) | `internal/sshclient/executor.go` |
| 敏感输出进入 AI 上下文或审计库 | stdout/stderr 返回前自动执行 PEM 私钥、JWT、密码环境变量等正则脱敏 | `internal/security/output_masker.go` |
| 事后无法追责 | 成功、失败、安全拦截全部写入 `audit_logs`（含 IP、密钥前缀、主机、命令、退出码、耗时） | `internal/services/audit_service.go` |
| 管理后台越权或令牌滥用 | JWT + `user_sessions` 实时吊销 + `token_version` 强制踢出 + RBAC 权限点 + 系统操作日志 | `internal/middleware/auth.go`、`internal/services/auth_service.go` |
