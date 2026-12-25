package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/services"
	"github.com/redgreat/shell_mcp_server/internal/utils"
)

type HostHandler struct {
	ctx *AppContext
}

func NewHostHandler(ctx *AppContext) *HostHandler {
	return &HostHandler{ctx: ctx}
}

func (h *HostHandler) List(c *gin.Context) {
	page, pageSize := parsePageParams(c)
	items, total, err := h.ctx.HostSvc.List(page, pageSize, c.Query("keyword"), c.Query("group_name"))
	if err != nil {
		utils.InternalServerError(c, "查询主机列表失败: "+err.Error())
		return
	}
	utils.Success(c, utils.PageData{
		Data:     items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *HostHandler) ListAll(c *gin.Context) {
	items, err := h.ctx.HostSvc.ListAllActive()
	if err != nil {
		utils.InternalServerError(c, "查询可用主机列表失败: "+err.Error())
		return
	}
	utils.Success(c, items)
}

func (h *HostHandler) Create(c *gin.Context) {
	var req services.SaveHostInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "主机参数不完整")
		return
	}
	view, err := h.ctx.HostSvc.Create(currentActorID(c), req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "create_ssh_host", "ssh_host", &view.ID, models.JSONMap{
		"name":  view.Name,
		"host":  view.Host,
		"port":  view.Port,
		"group": view.GroupName,
	})
	utils.Success(c, view)
}

func (h *HostHandler) Update(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的主机 ID")
		return
	}
	var req services.SaveHostInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "主机参数不完整")
		return
	}
	view, err := h.ctx.HostSvc.Update(id, req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	if h.ctx.SSHPool != nil {
		h.ctx.SSHPool.Invalidate(id)
	}
	h.ctx.recordSystemOp(c, "update_ssh_host", "ssh_host", &id, models.JSONMap{
		"name": view.Name,
		"host": view.Host,
	})
	utils.Success(c, view)
}

func (h *HostHandler) DeletePreview(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的主机 ID")
		return
	}
	preview, err := h.ctx.HostSvc.DeletePreview(id)
	if err != nil {
		utils.NotFound(c, err.Error())
		return
	}
	utils.Success(c, preview)
}

func (h *HostHandler) Delete(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的主机 ID")
		return
	}
	if err := h.ctx.HostSvc.Delete(id); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	if h.ctx.SSHPool != nil {
		h.ctx.SSHPool.Invalidate(id)
	}
	h.ctx.recordSystemOp(c, "delete_ssh_host", "ssh_host", &id, nil)
	utils.SuccessWithMessage(c, "目标主机已删除", nil)
}

func (h *HostHandler) TestByID(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		utils.BadRequest(c, "无效的主机 ID")
		return
	}
	res, err := h.ctx.HostSvc.TestConnectionByID(id)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	h.ctx.recordSystemOp(c, "test_ssh_host", "ssh_host", &id, models.JSONMap{
		"ok":         res.OK,
		"latency_ms": res.LatencyMS,
	})
	utils.Success(c, res)
}

func (h *HostHandler) TestInput(c *gin.Context) {
	var req services.SaveHostInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "连接参数不完整")
		return
	}
	res, err := h.ctx.HostSvc.TestConnectionWithInput(req)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	utils.Success(c, res)
}
