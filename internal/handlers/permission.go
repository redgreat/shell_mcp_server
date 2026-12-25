package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/services"
	"github.com/redgreat/shell_mcp_server/internal/utils"
)

type PermissionHandler struct {
	ctx *AppContext
}

func NewPermissionHandler(ctx *AppContext) *PermissionHandler {
	return &PermissionHandler{ctx: ctx}
}

func (h *PermissionHandler) ListHostPermissions(c *gin.Context) {
	akID, _ := strconv.ParseUint(c.Query("access_key_id"), 10, 64)
	hostID, _ := strconv.ParseUint(c.Query("host_id"), 10, 64)
	items, err := h.ctx.PermSvc.ListHostPermissions(uint(akID), uint(hostID))
	if err != nil {
		utils.InternalServerError(c, "查询主机权限分配失败: "+err.Error())
		return
	}
	utils.Success(c, items)
}

func (h *PermissionHandler) UpsertHostPermission(c *gin.Context) {
	var req services.UpsertHostPermissionInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "授权参数不完整")
		return
	}
	perm, err := h.ctx.PermSvc.UpsertHostPermission(currentActorID(c), req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	pid := perm.ID
	h.ctx.recordSystemOp(c, "upsert_host_permission", "host_permission", &pid, models.JSONMap{
		"access_key_id":    perm.AccessKeyID,
		"host_id":          perm.HostID,
		"permission_level": perm.PermissionLevel,
		"allow_exec":       perm.AllowExec,
	})
	utils.Success(c, perm)
}

func (h *PermissionHandler) DeleteHostPermission(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的授权记录 ID")
		return
	}
	if err := h.ctx.PermSvc.DeleteHostPermission(id); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "delete_host_permission", "host_permission", &id, nil)
	utils.SuccessWithMessage(c, "授权已撤销", nil)
}

func (h *PermissionHandler) ListSecurityRules(c *gin.Context) {
	rules, err := h.ctx.PermSvc.ListSecurityRules()
	if err != nil {
		utils.InternalServerError(c, "查询安全策略规则失败: "+err.Error())
		return
	}
	utils.Success(c, rules)
}

func (h *PermissionHandler) SaveSecurityRule(c *gin.Context) {
	var req models.GlobalSecurityRule
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "安全规则参数无效")
		return
	}
	rule, err := h.ctx.PermSvc.SaveSecurityRule(req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	rid := rule.ID
	h.ctx.recordSystemOp(c, "save_security_rule", "security_rule", &rid, models.JSONMap{
		"name":    rule.Name,
		"pattern": rule.Pattern,
		"action":  rule.Action,
	})
	utils.Success(c, rule)
}

func (h *PermissionHandler) DeleteSecurityRule(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的规则 ID")
		return
	}
	if err := h.ctx.PermSvc.DeleteSecurityRule(id); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "delete_security_rule", "security_rule", &id, nil)
	utils.SuccessWithMessage(c, "安全规则已删除", nil)
}
