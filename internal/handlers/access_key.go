package handlers

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/redgreat/shell_mcp_server/internal/config"
	"github.com/redgreat/shell_mcp_server/internal/middleware"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/services"
	"github.com/redgreat/shell_mcp_server/internal/utils"
)

type AccessKeyHandler struct {
	ctx *AppContext
}

func NewAccessKeyHandler(ctx *AppContext) *AccessKeyHandler {
	return &AccessKeyHandler{ctx: ctx}
}

func (h *AccessKeyHandler) List(c *gin.Context) {
	page, pageSize := parsePageParams(c)
	uid := middleware.CurrentUserID(c)
	roleCode := middleware.CurrentRoleCode(c)
	items, total, err := h.ctx.KeySvc.List(uid, roleCode, page, pageSize, c.Query("keyword"))
	if err != nil {
		utils.InternalServerError(c, "查询访问密钥失败: "+err.Error())
		return
	}
	utils.Success(c, utils.PageData{
		Data:     items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *AccessKeyHandler) Create(c *gin.Context) {
	var req services.CreateAccessKeyInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "访问密钥参数不完整")
		return
	}
	res, err := h.ctx.KeySvc.Create(currentActorID(c), req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	kid := res.AccessKey.ID
	h.ctx.recordSystemOp(c, "create_access_key", "access_key", &kid, models.JSONMap{
		"name":       res.AccessKey.Name,
		"key_prefix": res.AccessKey.KeyPrefix,
	})
	utils.Success(c, res)
}

func (h *AccessKeyHandler) Update(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的密钥 ID")
		return
	}
	var req services.UpdateAccessKeyInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请求参数无效")
		return
	}
	key, err := h.ctx.KeySvc.Update(id, req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "update_access_key", "access_key", &id, models.JSONMap{
		"name":   key.Name,
		"status": key.Status,
	})
	utils.Success(c, key)
}

func (h *AccessKeyHandler) Rotate(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的密钥 ID")
		return
	}
	res, err := h.ctx.KeySvc.Rotate(id)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "rotate_access_key", "access_key", &id, models.JSONMap{
		"key_prefix": res.AccessKey.KeyPrefix,
	})
	utils.Success(c, res)
}

func (h *AccessKeyHandler) Delete(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的密钥 ID")
		return
	}
	if err := h.ctx.KeySvc.Delete(id); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "delete_access_key", "access_key", &id, nil)
	utils.SuccessWithMessage(c, "访问密钥已删除", nil)
}

type collaboratorsRequest struct {
	UserIDs []uint `json:"user_ids"`
}

func (h *AccessKeyHandler) SetCollaborators(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的密钥 ID")
		return
	}
	var req collaboratorsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "用户 ID 列表格式无效")
		return
	}
	if err := h.ctx.KeySvc.SetCollaborators(id, req.UserIDs); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "assign_access_key_users", "access_key", &id, models.JSONMap{"user_ids": req.UserIDs})
	utils.SuccessWithMessage(c, "关联用户已更新", nil)
}

func (h *AccessKeyHandler) ListIPWhitelists(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的密钥 ID")
		return
	}
	rules, err := h.ctx.KeySvc.ListIPWhitelists(id)
	if err != nil {
		utils.InternalServerError(c, "查询 IP 白名单失败: "+err.Error())
		return
	}
	utils.Success(c, rules)
}

type addIPWhitelistRequest struct {
	CIDR        string `json:"cidr" binding:"required"`
	Description string `json:"description"`
}

func (h *AccessKeyHandler) AddIPWhitelist(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的密钥 ID")
		return
	}
	var req addIPWhitelistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请填写 IP 或 CIDR 规则")
		return
	}
	rule, err := h.ctx.KeySvc.AddIPWhitelist(id, req.CIDR, req.Description)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "add_ip_whitelist", "access_key", &id, models.JSONMap{"cidr": rule.CIDR})
	utils.Success(c, rule)
}

func (h *AccessKeyHandler) DeleteIPWhitelist(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的密钥 ID")
		return
	}
	ruleID, err := parseUintParam(c, "ruleId")
	if err != nil {
		utils.BadRequest(c, "无效的规则 ID")
		return
	}
	if err := h.ctx.KeySvc.DeleteIPWhitelist(id, ruleID); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "delete_ip_whitelist", "access_key", &id, models.JSONMap{"rule_id": ruleID})
	utils.SuccessWithMessage(c, "IP 白名单规则已删除", nil)
}

// ClientInfo 生成可直接复制到 Cursor / Trae / Claude Code 的 MCP 客户端接入配置。
func (h *AccessKeyHandler) ClientInfo(c *gin.Context) {
	baseURL := strings.TrimRight(config.AppConfig.Server.PublicBaseURL, "/")
	if baseURL == "" {
		scheme := "http"
		if c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
			scheme = "https"
		}
		baseURL = fmt.Sprintf("%s://%s", scheme, c.Request.Host)
	}
	ak := strings.TrimSpace(c.Query("key"))
	if ak == "" {
		ak = "<YOUR_MCP_ACCESS_KEY>"
	}

	mcpConfig := map[string]interface{}{
		"mcpServers": map[string]interface{}{
			"linux-shell-mcp": map[string]interface{}{
				"url": baseURL + "/mcp",
				"headers": map[string]string{
					"X-Access-Key": ak,
				},
			},
		},
	}
	sseConfig := map[string]interface{}{
		"mcpServers": map[string]interface{}{
			"linux-shell-mcp-sse": map[string]interface{}{
				"url": baseURL + "/mcp/sse",
				"headers": map[string]string{
					"X-Access-Key": ak,
				},
			},
		},
	}

	utils.Success(c, map[string]interface{}{
		"streamable_http_url": baseURL + "/mcp",
		"sse_url":             baseURL + "/mcp/sse",
		"tools_url":           baseURL + "/mcp/tools",
		"mcp_servers_json":    mcpConfig,
		"sse_servers_json":    sseConfig,
	})
}
