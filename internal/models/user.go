package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// StringList PostgreSQL JSONB 字符串数组类型。
type StringList []string

func (s *StringList) Scan(value interface{}) error {
	if value == nil {
		*s = StringList{}
		return nil
	}
	var raw []byte
	switch v := value.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("不支持的 StringList 数据源类型: %T", value)
	}
	if len(raw) == 0 {
		*s = StringList{}
		return nil
	}
	return json.Unmarshal(raw, s)
}

func (s StringList) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// User 后台管理账号。
type User struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	Username     string         `gorm:"size:64;uniqueIndex:uk_users_username;not null" json:"username"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	DisplayName  string         `gorm:"size:128;not null;default:''" json:"display_name"`
	Email        string         `gorm:"size:128;not null;default:''" json:"email"`
	RoleCode     string         `gorm:"size:32;index;not null;default:'user'" json:"role_code"`
	Status       int16          `gorm:"not null;default:1;index" json:"status"` // 1=启用, 0=禁用
	TokenVersion int            `gorm:"not null;default:1" json:"-"`
	LastLoginAt  *time.Time     `json:"last_login_at,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gormDeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string { return "users" }

// UserSession 后台登录会话与 JWT 黑名单。
type UserSession struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	TokenJTI  string    `gorm:"size:64;uniqueIndex:uk_user_sessions_jti;not null" json:"token_jti"`
	ClientIP  string    `gorm:"size:64;not null;default:''" json:"client_ip"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	Revoked   bool      `gorm:"not null;default:false;index" json:"revoked"`
	CreatedAt time.Time `json:"created_at"`
}

func (UserSession) TableName() string { return "user_sessions" }

// UserView 返回给前端的用户视图（附带权限点列表）。
type UserView struct {
	User
	RoleName        string   `json:"role_name"`
	PermissionCodes []string `json:"permissions"`
}
