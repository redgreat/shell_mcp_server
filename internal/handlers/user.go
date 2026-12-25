package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/services"
	"github.com/redgreat/shell_mcp_server/internal/utils"
)

type UserHandler struct {
	ctx *AppContext
}

func NewUserHandler(ctx *AppContext) *UserHandler {
	return &UserHandler{ctx: ctx}
}

func (h *UserHandler) List(c *gin.Context) {
	page, pageSize := parsePageParams(c)
	keyword := c.Query("keyword")
	items, total, err := h.ctx.UserSvc.List(page, pageSize, keyword)
	if err != nil {
		utils.InternalServerError(c, "查询账号列表失败: "+err.Error())
		return
	}
	utils.Success(c, utils.PageData{
		Data:     items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *UserHandler) Create(c *gin.Context) {
	var req services.CreateUserInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "账号参数不完整")
		return
	}
	user, err := h.ctx.UserSvc.Create(req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	uid := user.ID
	h.ctx.recordSystemOp(c, "create_user", "user", &uid, models.JSONMap{
		"username":  user.Username,
		"role_code": user.RoleCode,
	})
	utils.Success(c, user)
}

func (h *UserHandler) Update(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的用户 ID")
		return
	}
	var req services.UpdateUserInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请求参数无效")
		return
	}
	user, err := h.ctx.UserSvc.Update(id, req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "update_user", "user", &id, models.JSONMap{
		"target_username": user.Username,
		"role_code":       user.RoleCode,
		"status":          user.Status,
	})
	utils.Success(c, user)
}

type resetPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required"`
}

func (h *UserHandler) ResetPassword(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的用户 ID")
		return
	}
	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请填写新密码")
		return
	}
	if err := h.ctx.UserSvc.ResetPassword(id, req.NewPassword); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "reset_user_password", "user", &id, nil)
	utils.SuccessWithMessage(c, "密码已重置", nil)
}

func (h *UserHandler) Delete(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的用户 ID")
		return
	}
	if err := h.ctx.UserSvc.Delete(currentActorID(c), id); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "delete_user", "user", &id, nil)
	utils.SuccessWithMessage(c, "账号已删除", nil)
}

func parseUintParam(c *gin.Context, name string) (uint, error) {
	v, err := strconv.ParseUint(c.Param(name), 10, 64)
	return uint(v), err
}

func currentActorID(c *gin.Context) uint {
	v, _ := c.Get("user_id")
	id, _ := v.(uint)
	return id
}
