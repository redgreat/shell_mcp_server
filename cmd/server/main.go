package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redgreat/shell_mcp_server/internal/config"
	"github.com/redgreat/shell_mcp_server/internal/database"
	"github.com/redgreat/shell_mcp_server/internal/handlers"
	"github.com/redgreat/shell_mcp_server/internal/mcp"
	"github.com/redgreat/shell_mcp_server/internal/middleware"
	"github.com/redgreat/shell_mcp_server/internal/migrations"
	"github.com/redgreat/shell_mcp_server/internal/services"
	"github.com/redgreat/shell_mcp_server/internal/sshclient"
	"github.com/redgreat/shell_mcp_server/internal/utils"
)

func main() {
	applyMemoryLimit()

	configPath := strings.TrimSpace(os.Getenv("CONFIG_PATH"))
	if configPath == "" {
		configPath = "configs/config.yaml"
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("加载配置失败（请先复制 configs/config.yaml.sample 为 configs/config.yaml）: %v", err)
	}

	setupLogging(cfg.Log.OutputPath)

	if cfg.Server.Mode != "" {
		gin.SetMode(cfg.Server.Mode)
	}

	db, err := database.Init(cfg.Database)
	if err != nil {
		log.Fatalf("初始化 PostgreSQL 失败: %v", err)
	}
	defer database.Close()

	if err := migrations.Run(db); err != nil {
		log.Fatalf("执行数据库迁移失败: %v", err)
	}

	idleTTL := time.Duration(cfg.SSH.PoolIdleSeconds) * time.Second
	sshPool := sshclient.NewPool(idleTTL)
	defer sshPool.Close()

	authSvc := services.NewAuthService(db)
	userSvc := services.NewUserService(db)
	rbacSvc := services.NewRBACService(db)
	hostSvc := services.NewHostService(db)
	keySvc := services.NewAccessKeyService(db)
	permSvc := services.NewPermissionService(db)
	auditSvc := services.NewAuditService(db)
	execSvc := services.NewSSHExecService(hostSvc, permSvc, auditSvc, sshPool)
	aiCfgSvc := services.NewAIConfigService(db)

	appCtx := &handlers.AppContext{
		AuthSvc:     authSvc,
		UserSvc:     userSvc,
		RBACSvc:     rbacSvc,
		HostSvc:     hostSvc,
		KeySvc:      keySvc,
		PermSvc:     permSvc,
		AuditSvc:    auditSvc,
		ExecSvc:     execSvc,
		AIConfigSvc: aiCfgSvc,
		SSHPool:     sshPool,
	}

	authHandler := handlers.NewAuthHandler(appCtx)
	userHandler := handlers.NewUserHandler(appCtx)
	rbacHandler := handlers.NewRBACHandler(appCtx)
	hostHandler := handlers.NewHostHandler(appCtx)
	keyHandler := handlers.NewAccessKeyHandler(appCtx)
	permHandler := handlers.NewPermissionHandler(appCtx)
	auditHandler := handlers.NewAuditHandler(appCtx)
	aiHandler := handlers.NewAIConfigHandler(appCtx)
	sysHandler := handlers.NewSystemHandler()

	mcpServer := mcp.NewServer(cfg.MCP, keySvc, permSvc, execSvc, auditSvc)

	router := gin.New()
	router.Use(middleware.Logger(), middleware.CORS(), gin.Recovery())

	// 健康检查
	router.GET("/health", sysHandler.Health)

	// MCP 协议端点：Streamable HTTP (/mcp) + SSE (/mcp/sse, /mcp/message) + 简化 HTTP (/mcp/tools, /mcp/call)
	mcpServer.RegisterRoutes(router)

	// 后台管理 REST API（统一挂载 /api/*，避免与 SPA 路由冲突）
	api := router.Group("/api")
	{
		api.POST("/auth/login", authHandler.Login)

		authed := api.Group("")
		authed.Use(middleware.AuthMiddleware())
		{
			authed.POST("/auth/logout", authHandler.Logout)
			authed.GET("/profile", authHandler.Profile)
			authed.POST("/auth/change-password", authHandler.ChangePassword)
			authed.GET("/system/info", sysHandler.Info)

			authed.GET("/dashboard/stats", middleware.RequirePermission("dashboard:view"), auditHandler.DashboardStats)

			// 账号管理
			authed.GET("/users", middleware.RequirePermission("user:read"), userHandler.List)
			authed.POST("/users", middleware.RequirePermission("user:write"), userHandler.Create)
			authed.PUT("/users/:id", middleware.RequirePermission("user:write"), userHandler.Update)
			authed.POST("/users/:id/reset-password", middleware.RequirePermission("user:write"), userHandler.ResetPassword)
			authed.DELETE("/users/:id", middleware.RequirePermission("user:write"), userHandler.Delete)

			// 角色与权限 RBAC
			authed.GET("/roles", middleware.RequirePermission("role:read"), rbacHandler.ListRoles)
			authed.POST("/roles", middleware.RequirePermission("role:write"), rbacHandler.CreateRole)
			authed.PUT("/roles/:id", middleware.RequirePermission("role:write"), rbacHandler.UpdateRole)
			authed.DELETE("/roles/:id", middleware.RequirePermission("role:write"), rbacHandler.DeleteRole)
			authed.GET("/permissions", rbacHandler.ListPermissions)

			// 目标 Linux SSH 主机管理
			authed.GET("/hosts", middleware.RequirePermission("host:read"), hostHandler.List)
			authed.GET("/hosts/all", middleware.RequirePermission("host:read"), hostHandler.ListAll)
			authed.POST("/hosts/test", middleware.RequirePermission("host:write"), hostHandler.TestInput)
			authed.POST("/hosts", middleware.RequirePermission("host:write"), hostHandler.Create)
			authed.PUT("/hosts/:id", middleware.RequirePermission("host:write"), hostHandler.Update)
			authed.GET("/hosts/:id/delete-preview", middleware.RequirePermission("host:write"), hostHandler.DeletePreview)
			authed.POST("/hosts/:id/test", middleware.RequirePermission("host:write"), hostHandler.TestByID)
			authed.DELETE("/hosts/:id", middleware.RequirePermission("host:write"), hostHandler.Delete)

			// MCP 访问密钥与 IP 白名单
			authed.GET("/access-keys", middleware.RequirePermission("key:read"), keyHandler.List)
			authed.POST("/access-keys", middleware.RequirePermission("key:write"), keyHandler.Create)
			authed.PUT("/access-keys/:id", middleware.RequirePermission("key:write"), keyHandler.Update)
			authed.POST("/access-keys/:id/rotate", middleware.RequirePermission("key:write"), keyHandler.Rotate)
			authed.DELETE("/access-keys/:id", middleware.RequirePermission("key:write"), keyHandler.Delete)
			authed.PUT("/access-keys/:id/users", middleware.RequirePermission("key:write"), keyHandler.SetCollaborators)
			authed.GET("/access-keys/:id/whitelists", middleware.RequirePermission("key:read"), keyHandler.ListIPWhitelists)
			authed.POST("/access-keys/:id/whitelists", middleware.RequirePermission("key:write"), keyHandler.AddIPWhitelist)
			authed.DELETE("/access-keys/:id/whitelists/:ruleId", middleware.RequirePermission("key:write"), keyHandler.DeleteIPWhitelist)
			authed.GET("/mcp/client-info", keyHandler.ClientInfo)

			// 主机级授权与全局安全策略
			authed.GET("/host-permissions", middleware.RequirePermission("permission:read"), permHandler.ListHostPermissions)
			authed.POST("/host-permissions", middleware.RequirePermission("permission:write"), permHandler.UpsertHostPermission)
			authed.DELETE("/host-permissions/:id", middleware.RequirePermission("permission:write"), permHandler.DeleteHostPermission)

			authed.GET("/security-rules", middleware.RequirePermission("permission:read"), permHandler.ListSecurityRules)
			authed.POST("/security-rules", middleware.RequirePermission("permission:write"), permHandler.SaveSecurityRule)
			authed.DELETE("/security-rules/:id", middleware.RequirePermission("permission:write"), permHandler.DeleteSecurityRule)

			// 审计日志
			authed.GET("/audit/logs", middleware.RequirePermission("audit:read"), auditHandler.ListAuditLogs)
			authed.GET("/audit/system-logs", middleware.RequirePermission("audit:read"), auditHandler.ListSystemLogs)

			// AI / MCP 接入与内置 LLM 配置
			authed.GET("/ai/configs", middleware.RequirePermission("ai:read"), aiHandler.List)
			authed.POST("/ai/configs", middleware.RequirePermission("ai:write"), aiHandler.Save)
			authed.DELETE("/ai/configs/:id", middleware.RequirePermission("ai:write"), aiHandler.Delete)
		}
	}

	// 静态资源与 SPA 兜底（与 mergewong 保持一致：读取磁盘 web/dist）
	mountWebSPA(router)

	srv := &http.Server{
		Addr:              cfg.Server.Addr(),
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("Shell MCP Server 启动成功 version=%s addr=%s mcp_enabled=%v", config.Version, cfg.Server.Addr(), cfg.MCP.Enabled)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP 服务异常退出: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("收到退出信号，正在优雅关闭服务...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("服务关闭超时: %v", err)
	}
}

func mountWebSPA(router *gin.Engine) {
	distDir := filepath.Join("web", "dist")
	indexFile := filepath.Join(distDir, "index.html")
	if _, err := os.Stat(indexFile); err != nil {
		log.Printf("未检测到前端构建产物 %s，将仅提供 /api/* 与 /mcp/* 接口", indexFile)
		router.NoRoute(func(c *gin.Context) {
			p := c.Request.URL.Path
			if strings.HasPrefix(p, "/api") {
				utils.NotFound(c, "接口不存在")
				return
			}
			if strings.HasPrefix(p, "/mcp") {
				c.JSON(http.StatusNotFound, gin.H{"error": "MCP 端点不存在"})
				return
			}
			c.String(http.StatusOK, "Shell MCP Server 后端运行中（请先构建 web/dist 以启用管理台）")
		})
		return
	}

	router.Static("/assets", filepath.Join(distDir, "assets"))
	if _, err := os.Stat(filepath.Join(distDir, "favicon.svg")); err == nil {
		router.StaticFile("/favicon.svg", filepath.Join(distDir, "favicon.svg"))
	}
	if _, err := os.Stat(filepath.Join(distDir, "favicon.ico")); err == nil {
		router.StaticFile("/favicon.ico", filepath.Join(distDir, "favicon.ico"))
	}
	router.GET("/", func(c *gin.Context) {
		c.File(indexFile)
	})
	router.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api") {
			utils.NotFound(c, "接口不存在")
			return
		}
		if strings.HasPrefix(p, "/mcp") {
			c.JSON(http.StatusNotFound, gin.H{"error": "MCP 端点不存在"})
			return
		}
		c.File(indexFile)
	})
}

func setupLogging(outputPath string) {
	if strings.TrimSpace(outputPath) == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		log.Printf("创建日志目录失败: %v", err)
		return
	}
	f, err := os.OpenFile(outputPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.Printf("打开日志文件失败: %v", err)
		return
	}
	log.SetOutput(io.MultiWriter(os.Stdout, f))
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func applyMemoryLimit() {
	if os.Getenv("GOMEMLIMIT") != "" {
		return
	}
	// Linux cgroup v2 内存感知，与 mergewong 保持一致
	raw, err := os.ReadFile("/sys/fs/cgroup/memory.max")
	if err != nil {
		return
	}
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "max" {
		return
	}
	var limitBytes int64
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return
		}
		limitBytes = limitBytes*10 + int64(ch-'0')
	}
	if limitBytes > 64*1024*1024 {
		debug.SetMemoryLimit(int64(float64(limitBytes) * 0.9))
	}
}
