package models

import (
	"time"

	"gorm.io/gorm"
)

// gormDeletedAt 别名便于模型统一书写。
type gormDeletedAt = gorm.DeletedAt

// SSHHost 目标 Linux SSH 主机资产。
type SSHHost struct {
	ID                 uint           `gorm:"primarykey" json:"id"`
	Name               string         `gorm:"size:128;uniqueIndex:uk_ssh_hosts_name;not null" json:"name"`
	Host               string         `gorm:"size:255;not null" json:"host"`
	Port               int            `gorm:"not null;default:22" json:"port"`
	Username           string         `gorm:"size:64;not null" json:"username"`
	AuthType           string         `gorm:"size:20;not null;default:'password'" json:"auth_type"` // password | private_key
	PasswordEnc        string         `gorm:"type:text;not null;default:''" json:"-"`
	PrivateKeyEnc      string         `gorm:"type:text;not null;default:''" json:"-"`
	PassphraseEnc      string         `gorm:"type:text;not null;default:''" json:"-"`
	HostKeyFingerprint string         `gorm:"size:255;not null;default:''" json:"host_key_fingerprint"`
	GroupName          string         `gorm:"size:64;index;not null;default:'default'" json:"group_name"`
	Tags               StringList     `gorm:"type:jsonb;not null;default:'[]'" json:"tags"`
	DefaultWorkdir     string         `gorm:"size:255;not null;default:''" json:"default_workdir"`
	DefaultTimeoutSec  int            `gorm:"not null;default:30" json:"default_timeout_sec"`
	Description        string         `gorm:"size:255;not null;default:''" json:"description"`
	Status             int16          `gorm:"not null;default:1;index" json:"status"` // 1=启用, 0=禁用
	CreatedBy          *uint          `json:"created_by,omitempty"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}

func (SSHHost) TableName() string { return "ssh_hosts" }

// SSHHostView 返回给后台与 MCP 的脱敏主机视图。
type SSHHostView struct {
	ID                 uint       `json:"id"`
	Name               string     `json:"name"`
	Host               string     `json:"host"`
	Port               int        `json:"port"`
	Username           string     `json:"username"`
	AuthType           string     `json:"auth_type"`
	HasPassword        bool       `json:"has_password"`
	HasPrivateKey      bool       `json:"has_private_key"`
	HostKeyFingerprint string     `json:"host_key_fingerprint"`
	GroupName          string     `json:"group_name"`
	Tags               StringList `json:"tags"`
	DefaultWorkdir     string     `json:"default_workdir"`
	DefaultTimeoutSec  int        `json:"default_timeout_sec"`
	Description        string     `json:"description"`
	Status             int16      `json:"status"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

func (h SSHHost) ToView() SSHHostView {
	tags := h.Tags
	if tags == nil {
		tags = StringList{}
	}
	return SSHHostView{
		ID:                 h.ID,
		Name:               h.Name,
		Host:               h.Host,
		Port:               h.Port,
		Username:           h.Username,
		AuthType:           h.AuthType,
		HasPassword:        h.PasswordEnc != "",
		HasPrivateKey:      h.PrivateKeyEnc != "",
		HostKeyFingerprint: h.HostKeyFingerprint,
		GroupName:          h.GroupName,
		Tags:               tags,
		DefaultWorkdir:     h.DefaultWorkdir,
		DefaultTimeoutSec:  h.DefaultTimeoutSec,
		Description:        h.Description,
		Status:             h.Status,
		CreatedAt:          h.CreatedAt,
		UpdatedAt:          h.UpdatedAt,
	}
}
