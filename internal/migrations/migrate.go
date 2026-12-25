package migrations

import (
	"fmt"
	"log"

	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/utils"
	"gorm.io/gorm"
)

var allModels = []interface{}{
	&models.Role{},
	&models.Permission{},
	&models.RolePermission{},
	&models.User{},
	&models.UserSession{},
	&models.SSHHost{},
	&models.AccessKey{},
	&models.AccessKeyUser{},
	&models.IPWhitelist{},
	&models.HostPermission{},
	&models.GlobalSecurityRule{},
	&models.AuditLog{},
	&models.SystemLog{},
	&models.AIConfig{},
}

type defaultPermSpec struct {
	Code        string
	Name        string
	Module      string
	Description string
}

var defaultPermissions = []defaultPermSpec{
	{"dashboard:view", "查看总览仪表盘", "dashboard", "访问系统首页与运行统计"},
	{"host:read", "查看 SSH 主机", "host", "查看目标 Linux 主机列表与基本信息"},
	{"host:write", "管理 SSH 主机", "host", "新增、编辑、删除及测试目标 SSH 主机"},
	{"user:read", "查看账号列表", "user", "查看后台管理用户列表"},
	{"user:write", "管理后台账号", "user", "创建、编辑、禁用账号及重置密码"},
	{"role:read", "查看角色与权限", "rbac", "查看系统角色及权限点定义"},
	{"role:write", "分配角色与权限", "rbac", "创建角色并配置角色权限点"},
	{"key:read", "查看 MCP 访问密钥", "key", "查看有权访问的 MCP 访问密钥"},
	{"key:write", "管理 MCP 访问密钥", "key", "创建、启停、轮换、删除 MCP 访问密钥与 IP 白名单"},
	{"permission:read", "查看主机授权", "permission", "查看密钥对目标 SSH 主机的权限分配"},
	{"permission:write", "分配主机与策略权限", "permission", "配置密钥对目标主机的执行权限与全局安全规则"},
	{"audit:read", "查看审计日志", "audit", "查看 SSH/Shell 执行审计与系统操作日志"},
	{"ai:read", "查看 AI 接入配置", "ai", "查看 MCP 接入指引与内置 AI 配置"},
	{"ai:write", "管理内置 AI 配置", "ai", "修改内置 LLM 服务商与密钥配置"},
}

type defaultRoleSpec struct {
	Code        string
	Name        string
	Description string
	IsSystem    bool
	Permissions []string
}

var defaultRoles = []defaultRoleSpec{
	{
		Code:        "admin",
		Name:        "系统管理员",
		Description: "拥有全部账号、角色、主机、密钥、授权与安全策略管理权限",
		IsSystem:    true,
		Permissions: nil, // nil 表示拥有全部权限
	},
	{
		Code:        "operator",
		Name:        "运维工程师",
		Description: "可管理被分配的主机与 MCP 密钥、配置主机权限并查看审计日志",
		Permissions: []string{
			"dashboard:view", "host:read", "host:write", "user:read",
			"key:read", "key:write", "permission:read", "permission:write",
			"audit:read", "ai:read",
		},
	},
	{
		Code:        "auditor",
		Name:        "安全审计员",
		Description: "只读查看主机资产、授权配置与全部执行/系统审计日志",
		Permissions: []string{
			"dashboard:view", "host:read", "user:read", "role:read",
			"key:read", "permission:read", "audit:read", "ai:read",
		},
	},
	{
		Code:        "user",
		Name:        "普通成员",
		Description: "管理个人访问密钥并查看被授权主机及关联审计记录",
		Permissions: []string{
			"dashboard:view", "host:read", "key:read", "key:write",
			"permission:read", "audit:read", "ai:read",
		},
	},
}

var defaultSecurityRules = []models.GlobalSecurityRule{
	{Name: "禁止删除根目录", RuleType: "deny", Pattern: "rm -rf /", MatchMode: "prefix", RiskLevel: "critical", Action: "block", Description: "防止误删或恶意删除系统根目录", Status: 1},
	{Name: "禁止格式化文件系统", RuleType: "deny", Pattern: "mkfs", MatchMode: "prefix", RiskLevel: "critical", Action: "block", Description: "防止格式化磁盘分区", Status: 1},
	{Name: "禁止裸设备覆写", RuleType: "deny", Pattern: "dd if=", MatchMode: "prefix", RiskLevel: "critical", Action: "block", Description: "防止 dd 直接覆写磁盘设备", Status: 1},
	{Name: "禁止关闭主机", RuleType: "deny", Pattern: "shutdown", MatchMode: "prefix", RiskLevel: "high", Action: "block", Description: "防止通过 AI 调用直接关机", Status: 1},
	{Name: "禁止重启主机", RuleType: "deny", Pattern: "reboot", MatchMode: "prefix", RiskLevel: "high", Action: "block", Description: "防止未经审批重启生产主机", Status: 1},
}

// Run 执行 PostgreSQL 表结构自动迁移与默认数据初始化（幂等）。
func Run(db *gorm.DB) error {
	if err := db.AutoMigrate(allModels...); err != nil {
		return fmt.Errorf("数据库自动迁移失败: %w", err)
	}
	if err := seedRBAC(db); err != nil {
		return fmt.Errorf("初始化 RBAC 权限数据失败: %w", err)
	}
	if err := seedDefaultAdmin(db); err != nil {
		return fmt.Errorf("初始化默认管理员失败: %w", err)
	}
	if err := seedSecurityRules(db); err != nil {
		return fmt.Errorf("初始化默认安全规则失败: %w", err)
	}
	log.Println("数据库迁移与基础数据初始化完成")
	return nil
}

func seedRBAC(db *gorm.DB) error {
	permMap := make(map[string]models.Permission, len(defaultPermissions))
	for _, spec := range defaultPermissions {
		var p models.Permission
		err := db.Where("code = ?", spec.Code).First(&p).Error
		if err == gorm.ErrRecordNotFound {
			p = models.Permission{
				Code:        spec.Code,
				Name:        spec.Name,
				Module:      spec.Module,
				Description: spec.Description,
			}
			if err := db.Create(&p).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		permMap[spec.Code] = p
	}

	var allPerms []models.Permission
	if err := db.Find(&allPerms).Error; err != nil {
		return err
	}

	for _, rSpec := range defaultRoles {
		var role models.Role
		err := db.Where("code = ?", rSpec.Code).First(&role).Error
		if err == gorm.ErrRecordNotFound {
			role = models.Role{
				Code:        rSpec.Code,
				Name:        rSpec.Name,
				Description: rSpec.Description,
				IsSystem:    rSpec.IsSystem,
			}
			if err := db.Create(&role).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		// 仅在角色尚未配置任何权限时写入默认绑定，避免覆盖管理员后续自定义调整
		var count int64
		if err := db.Model(&models.RolePermission{}).Where("role_id = ?", role.ID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			if rSpec.Permissions == nil {
				for _, p := range allPerms {
					db.FirstOrCreate(&models.RolePermission{}, models.RolePermission{RoleID: role.ID, PermissionID: p.ID})
				}
			} else {
				for _, code := range rSpec.Permissions {
					if p, ok := permMap[code]; ok {
						db.FirstOrCreate(&models.RolePermission{}, models.RolePermission{RoleID: role.ID, PermissionID: p.ID})
					}
				}
			}
		}
	}
	return nil
}

func seedDefaultAdmin(db *gorm.DB) error {
	var adminCount int64
	if err := db.Model(&models.User{}).Where("role_code = ? AND deleted_at IS NULL", "admin").Count(&adminCount).Error; err != nil {
		return err
	}
	if adminCount > 0 {
		return nil
	}

	hash, err := utils.HashPassword("admin123")
	if err != nil {
		return err
	}
	admin := models.User{
		Username:     "admin",
		PasswordHash: hash,
		DisplayName:  "系统管理员",
		Email:        "admin@localhost",
		RoleCode:     "admin",
		Status:       1,
		TokenVersion: 1,
	}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}
	log.Println("已创建默认管理员账号 admin / admin123，请首次登录后立即修改密码")
	return nil
}

func seedSecurityRules(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.GlobalSecurityRule{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	for _, rule := range defaultSecurityRules {
		if err := db.Create(&rule).Error; err != nil {
			return err
		}
	}
	return nil
}
