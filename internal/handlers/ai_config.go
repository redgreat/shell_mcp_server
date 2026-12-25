package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/services"
	"github.com/redgreat/shell_mcp_server/internal/utils"
)

type AIConfigHandler struct {
	ctx *AppContext
}

func NewAIConfigHandler(ctx *AppContext) *AIConfigHandler {
	return &AIConfigHandler{ctx: ctx}
}

func (h *AIConfigHandler) List(c *gin.Context) {
	items, err := h.ctx.AIConfigSvc.List()
	if err != nil {
		utils.InternalServerError(c, "查询 AI 配置失败: "+err.Error())
		return
	}
	utils.Success(c, items)
}

func (h *AIConfigHandler) Save(c *gin.Context) {
	var req struct {
		ID uint `json:"id"`
		services.SaveAIConfigInput
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "AI 配置参数不完整")
		return
	}
	view, err := h.ctx.AIConfigSvc.Save(req.ID, req.SaveAIConfigInput)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "save_ai_config", "ai_config", &view.ID, models.JSONMap{
		"name":     view.Name,
		"provider": view.Provider,
		"model":    view.ModelName,
	})
	utils.Success(c, view)
}

func (h *AIConfigHandler) Delete(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的配置 ID")
		return
	}
	if err := h.ctx.AIConfigSvc.Delete(id); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "delete_ai_config", "ai_config", &id, nil)
	utils.SuccessWithMessage(c, "AI 配置已删除", nil)
}
