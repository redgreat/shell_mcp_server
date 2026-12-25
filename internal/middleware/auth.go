package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/redgreat/shell_mcp_server/internal/config"
	"github.com/redgreat/shell_mcp_server/internal/database"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/utils"
	"gorm.io/gorm"
)

const (
	CtxUserID     = "user_id"
	CtxUsername   = "username"
	CtxRoleCode   = "role_code"
	CtxTokenJTI   = "token_jti"
	CtxPermCodes  = "permission_codes"
)

// AuthMiddleware 校验 Bearer JWT、会话吊销状态、账号启用状态与 TokenVersion。
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			utils.Unauthorized(c, "缺少认证令牌")
			c.Abort()
			return
		}
		tokenStr := strings.TrimSpace(authHeader[7:])
		claims, err := utils.ParseJWT(tokenStr, config.AppConfig.Security.JWTSecret)
		if err != nil {
			utils.Unauthorized(c, "认证令牌无效或已过期")
			c.Abort()
			return
		}

		db, err := database.GetDB()
		if err != nil {
			utils.InternalServerError(c, "数据库未就绪")
			c.Abort()
			return
		}

		// 校验会话是否已被登出吊销
		var sess models.UserSession
		if err := db.Where("token_jti = ?", claims.JTI).First(&sess).Error; err != nil || sess.Revoked {
			utils.Unauthorized(c, "会话已失效，请重新登录")
			c.Abort()
			return
		}

		// 实时查库确认账号存在、启用且 token_version 一致
		var user models.User
		if err := db.Where("id = ?", claims.UserID).First(&user).Error; err != nil || user.Status != 1 {
			utils.Unauthorized(c, "账号不存在或已被禁用")
			c.Abort()
			return
		}
		if user.TokenVersion != claims.TokenVersion {
			utils.Unauthorized(c, "凭证已更新，请重新登录")
			c.Abort()
			return
		}

		perms := LoadUserPermissionCodes(db, user.RoleCode)
		c.Set(CtxUserID, user.ID)
		c.Set(CtxUsername, user.Username)
		c.Set(CtxRoleCode, user.RoleCode)
		c.Set(CtxTokenJTI, claims.JTI)
		c.Set(CtxPermCodes, perms)
		c.Next()
	}
}

// RequirePermission RBAC 细粒度权限点校验中间件。
func RequirePermission(permCode string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, _ := c.Get(CtxRoleCode)
		roleCode, _ := roleVal.(string)
		if roleCode == "admin" {
			c.Next()
			return
		}

		raw, exists := c.Get(CtxPermCodes)
		if exists {
			if codes, ok := raw.([]string); ok {
				for _, code := range codes {
					if code == permCode {
						c.Next()
						return
					}
				}
			}
		}

		utils.ErrorWithHTTPStatus(c, http.StatusForbidden, http.StatusForbidden, "无权执行该操作，缺少权限: "+permCode)
		c.Abort()
	}
}

// RequireRole 按角色编码限制访问。
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(c *gin.Context) {
		roleVal, _ := c.Get(CtxRoleCode)
		roleCode, _ := roleVal.(string)
		if _, ok := allowed[roleCode]; !ok {
			utils.Forbidden(c, "当前角色无权访问该接口")
			c.Abort()
			return
		}
		c.Next()
	}
}

// CurrentUserID 从 Gin 上下文提取当前登录用户 ID。
func CurrentUserID(c *gin.Context) uint {
	v, _ := c.Get(CtxUserID)
	id, _ := v.(uint)
	return id
}

// CurrentUsername 从 Gin 上下文提取当前登录用户名。
func CurrentUsername(c *gin.Context) string {
	v, _ := c.Get(CtxUsername)
	s, _ := v.(string)
	return s
}

// CurrentRoleCode 从 Gin 上下文提取当前登录用户角色编码。
func CurrentRoleCode(c *gin.Context) string {
	v, _ := c.Get(CtxRoleCode)
	s, _ := v.(string)
	return s
}

// CurrentJTI 从 Gin 上下文提取当前请求令牌的 JTI。
func CurrentJTI(c *gin.Context) string {
	v, _ := c.Get(CtxTokenJTI)
	s, _ := v.(string)
	return s
}

// LoadUserPermissionCodes 查询指定角色绑定的全部权限点编码。
func LoadUserPermissionCodes(db *gorm.DB, roleCode string) []string {
	if db == nil || roleCode == "" {
		return nil
	}
	if roleCode == "admin" {
		var codes []string
		db.Model(&models.Permission{}).Pluck("code", &codes)
		return codes
	}
	var codes []string
	db.Table("permissions").
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Joins("JOIN roles ON roles.id = role_permissions.role_id").
		Where("roles.code = ?", roleCode).
		Pluck("permissions.code", &codes)
	return codes
}
