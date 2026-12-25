package models

import "time"

// Role RBAC 角色定义。
type Role struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	Code        string    `gorm:"size:32;uniqueIndex:uk_roles_code;not null" json:"code"`
	Name        string    `gorm:"size:64;not null" json:"name"`
	Description string    `gorm:"size:255;not null;default:''" json:"description"`
	IsSystem    bool      `gorm:"not null;default:false" json:"is_system"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Role) TableName() string { return "roles" }

// Permission RBAC 权限点定义。
type Permission struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	Code        string    `gorm:"size:64;uniqueIndex:uk_permissions_code;not null" json:"code"`
	Name        string    `gorm:"size:128;not null" json:"name"`
	Module      string    `gorm:"size:32;index;not null" json:"module"`
	Description string    `gorm:"size:255;not null;default:''" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func (Permission) TableName() string { return "permissions" }

// RolePermission 角色与权限点关联。
type RolePermission struct {
	RoleID       uint `gorm:"primaryKey" json:"role_id"`
	PermissionID uint `gorm:"primaryKey" json:"permission_id"`
}

func (RolePermission) TableName() string { return "role_permissions" }

// RoleView 包含权限点列表的角色视图。
type RoleView struct {
	Role
	Permissions []Permission `json:"permissions"`
	UserCount   int64        `json:"user_count"`
}
