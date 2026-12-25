package handlers

import (
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
	"github.com/redgreat/shell_mcp_server/internal/config"
	"github.com/redgreat/shell_mcp_server/internal/utils"
)

type SystemHandler struct{}

func NewSystemHandler() *SystemHandler { return &SystemHandler{} }

func (h *SystemHandler) Health(c *gin.Context) {
	c.String(http.StatusOK, "ok")
}

func (h *SystemHandler) Info(c *gin.Context) {
	utils.Success(c, gin.H{
		"name":        "shell_mcp_server",
		"version":     config.Version,
		"commit":      config.Commit,
		"build_time":  config.BuildTime,
		"go_version":  runtime.Version(),
		"os":          runtime.GOOS,
		"arch":        runtime.GOARCH,
		"mcp_enabled": config.AppConfig != nil && config.AppConfig.MCP.Enabled,
	})
}
