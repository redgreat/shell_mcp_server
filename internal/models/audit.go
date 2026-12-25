package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// JSONMap PostgreSQL JSONB 通用对象。
type JSONMap map[string]interface{}

func (m *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*m = JSONMap{}
		return nil
	}
	var raw []byte
	switch v := value.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("不支持的 JSONMap 数据源类型: %T", value)
	}
	if len(raw) == 0 {
		*m = JSONMap{}
		return nil
	}
	return json.Unmarshal(raw, m)
}

func (m JSONMap) Value() (driver.Value, error) {
	if m == nil {
		return "{}", nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// AuditLog MCP 工具调用与远程 SSH/Shell 执行审计日志。
type AuditLog struct {
	ID            uint       `gorm:"primarykey" json:"id"`
	CreatedAt     time.Time  `gorm:"index" json:"created_at"`
	AccessKeyID   *uint      `gorm:"index" json:"access_key_id,omitempty"`
	KeyPrefix     string     `gorm:"size:24;not null;default:''" json:"key_prefix"`
	UserID        *uint      `gorm:"index" json:"user_id,omitempty"`
	ClientIP      string     `gorm:"size:64;not null;default:''" json:"client_ip"`
	SessionID     string     `gorm:"size:64;not null;default:''" json:"session_id"`
	HostID        *uint      `gorm:"index" json:"host_id,omitempty"`
	HostName      string     `gorm:"size:128;not null;default:''" json:"host_name"`
	ToolName      string     `gorm:"size:64;index;not null" json:"tool_name"`
	Command       string     `gorm:"type:text;not null;default:''" json:"command"`
	Workdir       string     `gorm:"size:255;not null;default:''" json:"workdir"`
	ExitCode      *int       `json:"exit_code,omitempty"`
	StdoutPreview string     `gorm:"type:text;not null;default:''" json:"stdout_preview"`
	StderrPreview string     `gorm:"type:text;not null;default:''" json:"stderr_preview"`
	DurationMS    int        `gorm:"not null;default:0" json:"duration_ms"`
	Status        string     `gorm:"size:24;index;not null;default:'success'" json:"status"` // success | failed | blocked
	RiskLevel     string     `gorm:"size:16;not null;default:'low'" json:"risk_level"`
	BlockedReason string     `gorm:"size:255;not null;default:''" json:"blocked_reason"`
	ErrorMessage  string     `gorm:"type:text;not null;default:''" json:"error_message"`
	Metadata      JSONMap    `gorm:"type:jsonb;not null;default:'{}'" json:"metadata"`
}

func (AuditLog) TableName() string { return "audit_logs" }

// SystemLog 后台管理面操作审计日志。
type SystemLog struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	CreatedAt    time.Time `gorm:"index" json:"created_at"`
	UserID       *uint     `gorm:"index" json:"user_id,omitempty"`
	Username     string    `gorm:"size:64;not null;default:''" json:"username"`
	Operation    string    `gorm:"size:64;index;not null" json:"operation"`
	ResourceType string    `gorm:"size:64;index;not null" json:"resource_type"`
	ResourceID   *uint     `json:"resource_id,omitempty"`
	Details      JSONMap   `gorm:"type:jsonb;not null;default:'{}'" json:"details"`
	ClientIP     string    `gorm:"size:64;not null;default:''" json:"client_ip"`
}

func (SystemLog) TableName() string { return "system_logs" }
