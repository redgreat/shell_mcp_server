-- =============================================================================
-- Shell MCP Server - PostgreSQL 初始化建表脚本
-- 适用数据库：PostgreSQL 14+
-- 说明：
--   1. 正常启动服务时会执行 internal/migrations 自动建表与默认 RBAC 数据初始化；
--   2. 本文件作为标准 DDL 基线与审计参考，可在空库中直接手工执行。
-- =============================================================================

BEGIN;

-- 1. 后台管理账号表
CREATE TABLE IF NOT EXISTS users (
    id              BIGSERIAL PRIMARY KEY,
    username        VARCHAR(64) NOT NULL,
    password_hash   VARCHAR(255) NOT NULL,
    display_name    VARCHAR(128) NOT NULL DEFAULT '',
    email           VARCHAR(128) NOT NULL DEFAULT '',
    role_code       VARCHAR(32) NOT NULL DEFAULT 'user',
    status          SMALLINT NOT NULL DEFAULT 1,
    token_version   INT NOT NULL DEFAULT 1,
    last_login_at   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ,
    CONSTRAINT uk_users_username UNIQUE (username),
    CONSTRAINT ck_users_status CHECK (status IN (0, 1))
);
CREATE INDEX IF NOT EXISTS idx_users_role_code ON users (role_code);
CREATE INDEX IF NOT EXISTS idx_users_status ON users (status);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users (deleted_at);

COMMENT ON TABLE users IS '后台管理用户账号表';
COMMENT ON COLUMN users.role_code IS '角色编码：admin/operator/auditor/user';
COMMENT ON COLUMN users.status IS '账号状态：1=启用，0=禁用';
COMMENT ON COLUMN users.token_version IS 'JWT 版本号，改密或强制下线时自增使旧令牌失效';

-- 2. RBAC 角色表
CREATE TABLE IF NOT EXISTS roles (
    id              BIGSERIAL PRIMARY KEY,
    code            VARCHAR(32) NOT NULL,
    name            VARCHAR(64) NOT NULL,
    description     VARCHAR(255) NOT NULL DEFAULT '',
    is_system       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uk_roles_code UNIQUE (code)
);

COMMENT ON TABLE roles IS 'RBAC 角色表';

-- 3. RBAC 权限点表
CREATE TABLE IF NOT EXISTS permissions (
    id              BIGSERIAL PRIMARY KEY,
    code            VARCHAR(64) NOT NULL,
    name            VARCHAR(128) NOT NULL,
    module          VARCHAR(32) NOT NULL,
    description     VARCHAR(255) NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uk_permissions_code UNIQUE (code)
);
CREATE INDEX IF NOT EXISTS idx_permissions_module ON permissions (module);

COMMENT ON TABLE permissions IS 'RBAC 权限点定义表';

-- 4. 角色-权限点关联表
CREATE TABLE IF NOT EXISTS role_permissions (
    role_id         BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id   BIGINT NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

COMMENT ON TABLE role_permissions IS '角色与权限点多对多关联表';

-- 5. 后台登录会话表（JWT 吊销与审计）
CREATE TABLE IF NOT EXISTS user_sessions (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_jti       VARCHAR(64) NOT NULL,
    client_ip       VARCHAR(64) NOT NULL DEFAULT '',
    expires_at      TIMESTAMPTZ NOT NULL,
    revoked         BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uk_user_sessions_jti UNIQUE (token_jti)
);
CREATE INDEX IF NOT EXISTS idx_user_sessions_user_id ON user_sessions (user_id);
CREATE INDEX IF NOT EXISTS idx_user_sessions_revoked ON user_sessions (revoked);

COMMENT ON TABLE user_sessions IS '后台登录会话与 JWT 黑名单表';

-- 6. 目标 Linux SSH 主机资产表
CREATE TABLE IF NOT EXISTS ssh_hosts (
    id                      BIGSERIAL PRIMARY KEY,
    name                    VARCHAR(128) NOT NULL,
    host                    VARCHAR(255) NOT NULL,
    port                    INT NOT NULL DEFAULT 22,
    username                VARCHAR(64) NOT NULL,
    auth_type               VARCHAR(20) NOT NULL DEFAULT 'password',
    password_enc            TEXT NOT NULL DEFAULT '',
    private_key_enc         TEXT NOT NULL DEFAULT '',
    passphrase_enc          TEXT NOT NULL DEFAULT '',
    host_key_fingerprint    VARCHAR(255) NOT NULL DEFAULT '',
    group_name              VARCHAR(64) NOT NULL DEFAULT 'default',
    tags                    JSONB NOT NULL DEFAULT '[]'::jsonb,
    default_workdir         VARCHAR(255) NOT NULL DEFAULT '',
    default_timeout_sec     INT NOT NULL DEFAULT 30,
    description             VARCHAR(255) NOT NULL DEFAULT '',
    status                  SMALLINT NOT NULL DEFAULT 1,
    created_by              BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at              TIMESTAMPTZ,
    CONSTRAINT uk_ssh_hosts_name UNIQUE (name),
    CONSTRAINT ck_ssh_hosts_port CHECK (port BETWEEN 1 AND 65535),
    CONSTRAINT ck_ssh_hosts_auth_type CHECK (auth_type IN ('password', 'private_key')),
    CONSTRAINT ck_ssh_hosts_status CHECK (status IN (0, 1))
);
CREATE INDEX IF NOT EXISTS idx_ssh_hosts_group_name ON ssh_hosts (group_name);
CREATE INDEX IF NOT EXISTS idx_ssh_hosts_status ON ssh_hosts (status);
CREATE INDEX IF NOT EXISTS idx_ssh_hosts_deleted_at ON ssh_hosts (deleted_at);

COMMENT ON TABLE ssh_hosts IS '目标 Linux SSH 主机资产表';
COMMENT ON COLUMN ssh_hosts.auth_type IS 'SSH 认证方式：password / private_key';
COMMENT ON COLUMN ssh_hosts.password_enc IS '经 AES-256-GCM 加密的 SSH 密码密文';
COMMENT ON COLUMN ssh_hosts.private_key_enc IS '经 AES-256-GCM 加密的 SSH 私钥密文';
COMMENT ON COLUMN ssh_hosts.passphrase_enc IS '经 AES-256-GCM 加密的私钥口令密文';

-- 7. MCP 访问密钥表（面向 AI 客户端）
CREATE TABLE IF NOT EXISTS access_keys (
    id                  BIGSERIAL PRIMARY KEY,
    name                VARCHAR(128) NOT NULL,
    key_prefix          VARCHAR(24) NOT NULL,
    key_hash            VARCHAR(128) NOT NULL,
    user_id             BIGINT REFERENCES users(id) ON DELETE SET NULL,
    description         VARCHAR(255) NOT NULL DEFAULT '',
    status              SMALLINT NOT NULL DEFAULT 1,
    risk_check_enabled  BOOLEAN NOT NULL DEFAULT TRUE,
    expires_at          TIMESTAMPTZ,
    last_used_at        TIMESTAMPTZ,
    created_by          BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ,
    CONSTRAINT uk_access_keys_hash UNIQUE (key_hash),
    CONSTRAINT ck_access_keys_status CHECK (status IN (0, 1))
);
CREATE INDEX IF NOT EXISTS idx_access_keys_prefix ON access_keys (key_prefix);
CREATE INDEX IF NOT EXISTS idx_access_keys_user_id ON access_keys (user_id);
CREATE INDEX IF NOT EXISTS idx_access_keys_status ON access_keys (status);
CREATE INDEX IF NOT EXISTS idx_access_keys_deleted_at ON access_keys (deleted_at);

COMMENT ON TABLE access_keys IS 'MCP 访问密钥表（数据库仅存 SHA-256 哈希与前缀）';
COMMENT ON COLUMN access_keys.risk_check_enabled IS '是否开启 Shell 命令风险拦截';

-- 8. 访问密钥与后台账号协作关联表
CREATE TABLE IF NOT EXISTS access_key_users (
    id              BIGSERIAL PRIMARY KEY,
    access_key_id   BIGINT NOT NULL REFERENCES access_keys(id) ON DELETE CASCADE,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uk_access_key_user UNIQUE (access_key_id, user_id)
);

COMMENT ON TABLE access_key_users IS 'MCP 访问密钥与后台用户归属/可见范围关联表';

-- 9. 访问密钥客户端 IP/CIDR 白名单表
CREATE TABLE IF NOT EXISTS ip_whitelists (
    id              BIGSERIAL PRIMARY KEY,
    access_key_id   BIGINT NOT NULL REFERENCES access_keys(id) ON DELETE CASCADE,
    cidr            VARCHAR(64) NOT NULL,
    description     VARCHAR(255) NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uk_ip_whitelist_key_cidr UNIQUE (access_key_id, cidr)
);
CREATE INDEX IF NOT EXISTS idx_ip_whitelists_key_id ON ip_whitelists (access_key_id);

COMMENT ON TABLE ip_whitelists IS 'MCP 访问密钥客户端 IP/CIDR 白名单（未配置则允许全部 IP）';

-- 10. 核心授权表：访问密钥 × 目标 SSH 主机权限与命令策略
CREATE TABLE IF NOT EXISTS host_permissions (
    id                  BIGSERIAL PRIMARY KEY,
    access_key_id       BIGINT NOT NULL REFERENCES access_keys(id) ON DELETE CASCADE,
    host_id             BIGINT NOT NULL REFERENCES ssh_hosts(id) ON DELETE CASCADE,
    permission_level    VARCHAR(24) NOT NULL DEFAULT 'read_only',
    allow_exec          BOOLEAN NOT NULL DEFAULT FALSE,
    allow_sftp_read     BOOLEAN NOT NULL DEFAULT FALSE,
    allow_sftp_write    BOOLEAN NOT NULL DEFAULT FALSE,
    allow_dangerous     BOOLEAN NOT NULL DEFAULT FALSE,
    command_allowlist   JSONB NOT NULL DEFAULT '[]'::jsonb,
    command_denylist    JSONB NOT NULL DEFAULT '[]'::jsonb,
    allowed_paths       JSONB NOT NULL DEFAULT '[]'::jsonb,
    max_timeout_sec     INT NOT NULL DEFAULT 30,
    created_by          BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uk_host_permissions_key_host UNIQUE (access_key_id, host_id),
    CONSTRAINT ck_host_permissions_level CHECK (permission_level IN ('read_only', 'restricted_exec', 'full_exec'))
);
CREATE INDEX IF NOT EXISTS idx_host_permissions_key_id ON host_permissions (access_key_id);
CREATE INDEX IF NOT EXISTS idx_host_permissions_host_id ON host_permissions (host_id);

COMMENT ON TABLE host_permissions IS 'MCP 访问密钥对目标 SSH 主机的权限与策略授权表';
COMMENT ON COLUMN host_permissions.permission_level IS '权限档位：read_only(只读探测) / restricted_exec(受限执行) / full_exec(完整执行)';

-- 11. 全局 Shell 命令安全规则表
CREATE TABLE IF NOT EXISTS global_security_rules (
    id              BIGSERIAL PRIMARY KEY,
    name            VARCHAR(128) NOT NULL,
    rule_type       VARCHAR(16) NOT NULL DEFAULT 'deny',
    pattern         VARCHAR(255) NOT NULL,
    match_mode      VARCHAR(16) NOT NULL DEFAULT 'prefix',
    risk_level      VARCHAR(16) NOT NULL DEFAULT 'high',
    action          VARCHAR(16) NOT NULL DEFAULT 'block',
    description     VARCHAR(255) NOT NULL DEFAULT '',
    status          SMALLINT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT ck_security_rules_type CHECK (rule_type IN ('allow', 'deny')),
    CONSTRAINT ck_security_rules_mode CHECK (match_mode IN ('prefix', 'regex')),
    CONSTRAINT ck_security_rules_action CHECK (action IN ('warn', 'block')),
    CONSTRAINT ck_security_rules_status CHECK (status IN (0, 1))
);

COMMENT ON TABLE global_security_rules IS '全局 Shell 命令安全策略表（防高危命令与越权操作）';

-- 12. MCP / SSH 运行态操作审计日志表
CREATE TABLE IF NOT EXISTS audit_logs (
    id              BIGSERIAL PRIMARY KEY,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    access_key_id   BIGINT REFERENCES access_keys(id) ON DELETE SET NULL,
    key_prefix      VARCHAR(24) NOT NULL DEFAULT '',
    user_id         BIGINT REFERENCES users(id) ON DELETE SET NULL,
    client_ip       VARCHAR(64) NOT NULL DEFAULT '',
    session_id      VARCHAR(64) NOT NULL DEFAULT '',
    host_id         BIGINT REFERENCES ssh_hosts(id) ON DELETE SET NULL,
    host_name       VARCHAR(128) NOT NULL DEFAULT '',
    tool_name       VARCHAR(64) NOT NULL,
    command         TEXT NOT NULL DEFAULT '',
    workdir         VARCHAR(255) NOT NULL DEFAULT '',
    exit_code       INT,
    stdout_preview  TEXT NOT NULL DEFAULT '',
    stderr_preview  TEXT NOT NULL DEFAULT '',
    duration_ms     INT NOT NULL DEFAULT 0,
    status          VARCHAR(24) NOT NULL DEFAULT 'success',
    risk_level      VARCHAR(16) NOT NULL DEFAULT 'low',
    blocked_reason  VARCHAR(255) NOT NULL DEFAULT '',
    error_message   TEXT NOT NULL DEFAULT '',
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb
);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_access_key_id ON audit_logs (access_key_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_host_id ON audit_logs (host_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_tool_name ON audit_logs (tool_name);
CREATE INDEX IF NOT EXISTS idx_audit_logs_status ON audit_logs (status);

COMMENT ON TABLE audit_logs IS 'MCP 工具调用与远程 SSH/Shell 执行审计日志表（资源删除后保留历史）';

-- 13. 后台管理操作审计日志表
CREATE TABLE IF NOT EXISTS system_logs (
    id              BIGSERIAL PRIMARY KEY,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    user_id         BIGINT REFERENCES users(id) ON DELETE SET NULL,
    username        VARCHAR(64) NOT NULL DEFAULT '',
    operation       VARCHAR(64) NOT NULL,
    resource_type   VARCHAR(64) NOT NULL,
    resource_id     BIGINT,
    details         JSONB NOT NULL DEFAULT '{}'::jsonb,
    client_ip       VARCHAR(64) NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_system_logs_created_at ON system_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_system_logs_operation ON system_logs (operation);
CREATE INDEX IF NOT EXISTS idx_system_logs_resource_type ON system_logs (resource_type);

COMMENT ON TABLE system_logs IS '后台管理面操作审计日志表';

-- 14. 可选内置 AI / LLM 配置表
CREATE TABLE IF NOT EXISTS ai_configs (
    id              BIGSERIAL PRIMARY KEY,
    name            VARCHAR(64) NOT NULL,
    provider        VARCHAR(32) NOT NULL DEFAULT 'openai',
    base_url        VARCHAR(255) NOT NULL DEFAULT '',
    api_key_enc     TEXT NOT NULL DEFAULT '',
    model_name      VARCHAR(128) NOT NULL DEFAULT '',
    is_active       BOOLEAN NOT NULL DEFAULT FALSE,
    timeout_sec     INT NOT NULL DEFAULT 30,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uk_ai_configs_name UNIQUE (name)
);

COMMENT ON TABLE ai_configs IS '内置 AI / LLM 服务配置表（可选）';

-- =============================================================================
-- 默认基础数据：RBAC 角色与权限点（与 internal/migrations/migrate.go 保持一致）
-- =============================================================================
INSERT INTO roles (code, name, description, is_system) VALUES
    ('admin',    '系统管理员', '拥有全部账号、角色、主机、密钥、授权与安全策略管理权限', TRUE),
    ('operator', '运维工程师', '可管理被分配的主机与 MCP 密钥、配置主机权限并查看审计日志', FALSE),
    ('auditor',  '安全审计员', '只读查看主机资产、授权配置与全部执行/系统审计日志', FALSE),
    ('user',     '普通成员',   '管理个人访问密钥并查看被授权主机及关联审计记录', FALSE)
ON CONFLICT (code) DO NOTHING;

INSERT INTO permissions (code, name, module, description) VALUES
    ('dashboard:view',      '查看总览仪表盘',     'dashboard', '访问系统首页与运行统计'),
    ('host:read',           '查看 SSH 主机',      'host',      '查看目标 Linux 主机列表与基本信息'),
    ('host:write',          '管理 SSH 主机',      'host',      '新增、编辑、删除及测试目标 SSH 主机'),
    ('user:read',           '查看账号列表',       'user',      '查看后台管理用户列表'),
    ('user:write',          '管理后台账号',       'user',      '创建、编辑、禁用账号及重置密码'),
    ('role:read',           '查看角色与权限',     'rbac',      '查看系统角色及权限点定义'),
    ('role:write',          '分配角色与权限',     'rbac',      '创建角色并配置角色权限点'),
    ('key:read',            '查看 MCP 访问密钥',  'key',       '查看有权访问的 MCP 访问密钥'),
    ('key:write',           '管理 MCP 访问密钥',  'key',       '创建、启停、轮换、删除 MCP 访问密钥与 IP 白名单'),
    ('permission:read',     '查看主机授权',       'permission','查看密钥对目标 SSH 主机的权限分配'),
    ('permission:write',    '分配主机与策略权限', 'permission','配置密钥对目标主机的执行权限与全局安全规则'),
    ('audit:read',          '查看审计日志',       'audit',     '查看 SSH/Shell 执行审计与系统操作日志'),
    ('ai:read',             '查看 AI 接入配置',   'ai',        '查看 MCP 接入指引与内置 AI 配置'),
    ('ai:write',            '管理内置 AI 配置',   'ai',        '修改内置 LLM 服务商与密钥配置')
ON CONFLICT (code) DO NOTHING;

-- 初始化 admin 角色拥有全部权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p WHERE r.code = 'admin'
ON CONFLICT DO NOTHING;

-- operator 角色权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code IN (
    'dashboard:view', 'host:read', 'host:write', 'user:read',
    'key:read', 'key:write', 'permission:read', 'permission:write',
    'audit:read', 'ai:read'
) WHERE r.code = 'operator'
ON CONFLICT DO NOTHING;

-- auditor 角色权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code IN (
    'dashboard:view', 'host:read', 'user:read', 'role:read',
    'key:read', 'permission:read', 'audit:read', 'ai:read'
) WHERE r.code = 'auditor'
ON CONFLICT DO NOTHING;

-- user 角色权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code IN (
    'dashboard:view', 'host:read', 'key:read', 'key:write',
    'permission:read', 'audit:read', 'ai:read'
) WHERE r.code = 'user'
ON CONFLICT DO NOTHING;

-- 默认高危 Shell 命令拦截规则示例
INSERT INTO global_security_rules (name, rule_type, pattern, match_mode, risk_level, action, description) VALUES
    ('禁止删除根目录',     'deny',   'rm -rf /',          'prefix', 'critical', 'block', '防止误删或恶意删除系统根目录'),
    ('禁止格式化文件系统', 'deny',   'mkfs',              'prefix', 'critical', 'block', '防止格式化磁盘分区'),
    ('禁止裸设备覆写',     'deny',   'dd if=',            'prefix', 'critical', 'block', '防止 dd 直接覆写磁盘设备'),
    ('禁止关闭主机',       'deny',   'shutdown',          'prefix', 'high',     'block', '防止通过 AI 调用直接关机'),
    ('禁止重启主机',       'deny',   'reboot',            'prefix', 'high',     'block', '防止未经审批重启生产主机')
ON CONFLICT DO NOTHING;

COMMIT;
