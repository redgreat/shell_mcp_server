package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/services"
	"github.com/redgreat/shell_mcp_server/internal/utils"
)

type RBACHandler struct {
	ctx *AppContext
}

func NewRBACHandler(ctx *AppContext) *RBACHandler {
	return &RBACHandler{ctx: ctx}
}

func (h *RBACHandler) ListRoles(c *gin.Context) {
	roles, err := h.ctx.RBACSvc.ListRoles()
	if err != nil {
		utils.InternalServerError(c, "查询角色列表失败: "+err.Error())
		return
	}
	utils.Success(c, roles)
}

func (h *RBACHandler) ListPermissions(c *gin.Context) {
	perms, err := h.ctx.RBACSvc.ListPermissions()
	if err != nil {
		utils.InternalServerError(c, "查询权限点失败: "+err.Error())
		return
	}
	utils.Success(c, perms)
}

func (h *RBACHandler) CreateRole(c *gin.Context) {
	var req services.SaveRoleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "角色参数不完整")
		return
	}
	role, err := h.ctx.RBACSvc.CreateRole(req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	rid := role.ID
	h.ctx.recordSystemOp(c, "create_role", "role", &rid, models.JSONMap{"code": role.Code, "name": role.Name})
	utils.Success(c, role)
}

func (h *RBACHandler) UpdateRole(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的角色 ID")
		return
	}
	var req services.SaveRoleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "角色参数不完整")
		return
	}
	if err := h.ctx.RBACSvc.UpdateRole(id, req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "update_role", "role", &id, models.JSONMap{"name": req.Name})
	utils.SuccessWithMessage(c, "角色与权限已更新", nil)
}

func (h *RBACHandler) DeleteRole(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的角色 ID")
		return
	}
	if err := h.ctx.RBACSvc.DeleteRole(id); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "delete_role", "role", &id, nil)
	utils.SuccessWithMessage(c, "角色已删除", nil)
}
