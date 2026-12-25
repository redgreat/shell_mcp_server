package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/redgreat/shell_mcp_server/internal/services"
	"github.com/redgreat/shell_mcp_server/internal/utils"
)

type AuditHandler struct {
	ctx *AppContext
}

func NewAuditHandler(ctx *AppContext) *AuditHandler {
	return &AuditHandler{ctx: ctx}
}

func (h *AuditHandler) ListAuditLogs(c *gin.Context) {
	page, pageSize := parsePageParams(c)
	akID, _ := strconv.ParseUint(c.Query("access_key_id"), 10, 64)
	hostID, _ := strconv.ParseUint(c.Query("host_id"), 10, 64)

	items, total, err := h.ctx.AuditSvc.ListAuditLogs(services.AuditLogFilter{
		Page:        page,
		PageSize:    pageSize,
		AccessKeyID: uint(akID),
		HostID:      uint(hostID),
		ToolName:    c.Query("tool_name"),
		Status:      c.Query("status"),
		Keyword:     c.Query("keyword"),
	})
	if err != nil {
		utils.InternalServerError(c, "查询执行审计日志失败: "+err.Error())
		return
	}
	utils.Success(c, utils.PageData{
		Data:     items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *AuditHandler) ListSystemLogs(c *gin.Context) {
	page, pageSize := parsePageParams(c)
	items, total, err := h.ctx.AuditSvc.ListSystemLogs(services.SystemLogFilter{
		Page:         page,
		PageSize:     pageSize,
		Operation:    c.Query("operation"),
		ResourceType: c.Query("resource_type"),
		Keyword:      c.Query("keyword"),
	})
	if err != nil {
		utils.InternalServerError(c, "查询系统操作日志失败: "+err.Error())
		return
	}
	utils.Success(c, utils.PageData{
		Data:     items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *AuditHandler) DashboardStats(c *gin.Context) {
	stats, err := h.ctx.AuditSvc.GetDashboardStats()
	if err != nil {
		utils.InternalServerError(c, "查询总览统计失败: "+err.Error())
		return
	}
	utils.Success(c, stats)
}
