package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/redgreat/shell_mcp_server/internal/middleware"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/utils"
)

type AuthHandler struct {
	ctx *AppContext
}

func NewAuthHandler(ctx *AppContext) *AuthHandler {
	return &AuthHandler{ctx: ctx}
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请输入用户名和密码")
		return
	}
	res, err := h.ctx.AuthSvc.Login(req.Username, req.Password, c.ClientIP())
	if err != nil {
		utils.Error(c, 401, err.Error())
		return
	}
	h.ctx.AuditSvc.RecordSystemLog(modelsSystemLoginLog(res.User.ID, res.User.Username, c.ClientIP()))
	utils.Success(c, res)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	jti := middleware.CurrentJTI(c)
	_ = h.ctx.AuthSvc.Logout(jti)
	h.ctx.recordSystemOp(c, "logout", "auth", nil, nil)
	utils.SuccessWithMessage(c, "已退出登录", nil)
}

func (h *AuthHandler) Profile(c *gin.Context) {
	uid := middleware.CurrentUserID(c)
	profile, err := h.ctx.AuthSvc.GetProfile(uid)
	if err != nil {
		utils.Unauthorized(c, err.Error())
		return
	}
	utils.Success(c, profile)
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请填写原密码和新密码")
		return
	}
	uid := middleware.CurrentUserID(c)
	if err := h.ctx.AuthSvc.ChangePassword(uid, req.OldPassword, req.NewPassword, middleware.CurrentJTI(c)); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "change_password", "auth", &uid, nil)
	utils.SuccessWithMessage(c, "密码修改成功", nil)
}

func modelsSystemLoginLog(uid uint, username, ip string) models.SystemLog {
	return models.SystemLog{
		UserID:       &uid,
		Username:     username,
		Operation:    "login",
		ResourceType: "auth",
		Details:      models.JSONMap{},
		ClientIP:     ip,
	}
}
