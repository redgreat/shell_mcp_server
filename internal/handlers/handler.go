package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/redgreat/shell_mcp_server/internal/middleware"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/services"
	"github.com/redgreat/shell_mcp_server/internal/sshclient"
)

// AppContext 统一依赖注入容器，由 main.go 装配后供各资源 Handler 共享。
type AppContext struct {
	AuthSvc     *services.AuthService
	UserSvc     *services.UserService
	RBACSvc     *services.RBACService
	HostSvc     *services.HostService
	KeySvc      *services.AccessKeyService
	PermSvc     *services.PermissionService
	AuditSvc    *services.AuditService
	ExecSvc     *services.SSHExecService
	AIConfigSvc *services.AIConfigService
	SSHPool     *sshclient.Pool
}

func parsePageParams(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	return page, pageSize
}

// recordSystemOp 统一记录后台管理操作审计日志（details 严禁包含明文密码/密钥）。
func (ctx *AppContext) recordSystemOp(c *gin.Context, operation, resourceType string, resourceID *uint, details models.JSONMap) {
	uid := middleware.CurrentUserID(c)
	uname := middleware.CurrentUsername(c)
	ctx.AuditSvc.RecordSystemLog(models.SystemLog{
		UserID:       &uid,
		Username:     uname,
		Operation:    operation,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Details:      details,
		ClientIP:     c.ClientIP(),
	})
}
