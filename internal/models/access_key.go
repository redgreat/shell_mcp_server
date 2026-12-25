package models

import "time"

const (
	PermLevelReadOnly        = "read_only"
	PermLevelRestrictedExec  = "restricted_exec"
	PermLevelFullExec        = "full_exec"
)

// AccessKey 面向 AI 客户端的 MCP 访问密钥（数据库仅存 SHA-256 哈希与前缀）。
type AccessKey struct {
	ID               uint           `gorm:"primarykey" json:"id"`
	Name             string         `gorm:"size:128;not null" json:"name"`
	KeyPrefix        string         `gorm:"size:24;index;not null" json:"key_prefix"`
	KeyHash          string         `gorm:"size:128;uniqueIndex:uk_access_keys_hash;not null" json:"-"`
	UserID           *uint          `gorm:"index" json:"user_id,omitempty"`
	Description      string         `gorm:"size:255;not null;default:''" json:"description"`
	Status           int16          `gorm:"not null;default:1;index" json:"status"` // 1=启用, 0=禁用
	RiskCheckEnabled bool           `gorm:"not null;default:true" json:"risk_check_enabled"`
	ExpiresAt        *time.Time     `json:"expires_at,omitempty"`
	LastUsedAt       *time.Time     `json:"last_used_at,omitempty"`
	CreatedBy        *uint          `json:"created_by,omitempty"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gormDeletedAt  `gorm:"index" json:"-"`
}

func (AccessKey) TableName() string { return "access_keys" }

// AccessKeyUser 访问密钥与后台用户的协作关联。
type AccessKeyUser struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	AccessKeyID uint      `gorm:"uniqueIndex:uk_access_key_user;not null" json:"access_key_id"`
	UserID      uint      `gorm:"uniqueIndex:uk_access_key_user;not null" json:"user_id"`
	CreatedAt   time.Time `json:"created_at"`
}

func (AccessKeyUser) TableName() string { return "access_key_users" }

// IPWhitelist 访问密钥客户端 IP/CIDR 白名单（未配置规则时允许全部 IP）。
type IPWhitelist struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	AccessKeyID uint      `gorm:"uniqueIndex:uk_ip_whitelist_key_cidr;index;not null" json:"access_key_id"`
	CIDR        string    `gorm:"size:64;uniqueIndex:uk_ip_whitelist_key_cidr;not null" json:"cidr"`
	Description string    `gorm:"size:255;not null;default:''" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func (IPWhitelist) TableName() string { return "ip_whitelists" }

// HostPermission 访问密钥 × 目标 SSH 主机的权限与命令策略授权。
type HostPermission struct {
	ID              uint       `gorm:"primarykey" json:"id"`
	AccessKeyID     uint       `gorm:"uniqueIndex:uk_host_permissions_key_host;index;not null" json:"access_key_id"`
	HostID          uint       `gorm:"uniqueIndex:uk_host_permissions_key_host;index;not null" json:"host_id"`
	PermissionLevel string     `gorm:"size:24;not null;default:'read_only'" json:"permission_level"`
	AllowExec       bool       `gorm:"not null;default:false" json:"allow_exec"`
	AllowSFTPRead   bool       `gorm:"not null;default:false" json:"allow_sftp_read"`
	AllowSFTPWrite  bool       `gorm:"not null;default:false" json:"allow_sftp_write"`
	AllowDangerous  bool       `gorm:"not null;default:false" json:"allow_dangerous"`
	CommandAllowlist StringList `gorm:"type:jsonb;not null;default:'[]'" json:"command_allowlist"`
	CommandDenylist  StringList `gorm:"type:jsonb;not null;default:'[]'" json:"command_denylist"`
	AllowedPaths     StringList `gorm:"type:jsonb;not null;default:'[]'" json:"allowed_paths"`
	MaxTimeoutSec    int        `gorm:"not null;default:30" json:"max_timeout_sec"`
	CreatedBy        *uint      `json:"created_by,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func (HostPermission) TableName() string { return "host_permissions" }

// AccessKeyView 包含关联统计的访问密钥视图。
type AccessKeyView struct {
	AccessKey
	OwnerUsername string `json:"owner_username"`
	HostCount     int64  `json:"host_count"`
	IPRuleCount   int64  `json:"ip_rule_count"`
}
