package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redgreat/shell_mcp_server/internal/config"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/security"
	"github.com/redgreat/shell_mcp_server/internal/services"
)

// Server 统一承载 MCP Streamable HTTP、SSE 与简化 HTTP 三套入口。
type Server struct {
	cfg        config.MCPConfig
	authSvc    *services.AccessKeyService
	permSvc    *services.PermissionService
	registry   *ToolRegistry
	sessions   *SessionManager
}

func NewServer(
	cfg config.MCPConfig,
	authSvc *services.AccessKeyService,
	permSvc *services.PermissionService,
	execSvc *services.SSHExecService,
	auditSvc *services.AuditService,
) *Server {
	reg := NewToolRegistry()
	RegisterDefaultTools(reg, execSvc, permSvc, auditSvc)
	return &Server{
		cfg:      cfg,
		authSvc:  authSvc,
		permSvc:  permSvc,
		registry: reg,
		sessions: NewSessionManager(30 * time.Minute),
	}
}

// RegisterRoutes 注册全部 MCP 协议端点。
func (s *Server) RegisterRoutes(r *gin.Engine) {
	if !s.cfg.Enabled {
		return
	}
	// 1. 标准 Streamable HTTP 端点（推荐新版本 AI 客户端使用）
	r.POST("/mcp", s.HandleStreamableHTTP)
	r.GET("/mcp", s.HandleStreamableMethodNotAllowed)

	// 2. 标准 SSE 协议端点（兼容 Cursor / Trae / Claude Desktop 等传统 SSE 客户端）
	r.GET("/mcp/sse", s.HandleSSEConnect)
	r.HEAD("/mcp/sse", s.HandleSSEProbe)
	r.POST("/mcp/message", s.HandleSSEMessage)
	r.POST("/mcp/sse", s.HandleStreamableHTTP)

	// 3. 简化 HTTP 调试与脚本调用端点（与 db_mcp_server 习惯保持一致）
	r.GET("/mcp/tools", s.HandleListToolsHTTP)
	r.POST("/mcp/call", s.HandleCallToolHTTP)
}

// HandleStreamableHTTP 处理 POST /mcp 与 POST /mcp/sse 的 JSON-RPC 2.0 请求。
func (s *Server) HandleStreamableHTTP(c *gin.Context) {
	if !s.checkOrigin(c) {
		return
	}
	if ver := strings.TrimSpace(c.GetHeader("MCP-Protocol-Version")); ver != "" && !isSupportedProtocolVersion(ver) {
		c.JSON(http.StatusBadRequest, rpcError(nil, -32000, "不支持的 MCP-Protocol-Version: "+ver))
		return
	}

	caller, ok := s.authenticateCaller(c, c.GetHeader("Mcp-Session-Id"))
	if !ok {
		return
	}

	body, err := s.readBody(c)
	if err != nil {
		return
	}

	reqs, batch, err := parseRPCRequests(body)
	if err != nil {
		c.JSON(http.StatusBadRequest, rpcError(nil, -32700, "无效的 JSON-RPC 请求体"))
		return
	}

	// 在 initialize 请求时按 Streamable HTTP 规范签发会话 ID 响应头
	for _, req := range reqs {
		if req.Method == "initialize" && caller.SessionID == "" {
			sess := s.sessions.Create(caller, false)
			caller.SessionID = sess.ID
			c.Header("Mcp-Session-Id", sess.ID)
		}
	}

	var responses []RPCResponse
	for _, req := range reqs {
		resp, isNotify := s.dispatchRPC(caller, req)
		if !isNotify {
			responses = append(responses, resp)
		}
	}
	if len(responses) == 0 {
		c.Status(http.StatusAccepted)
		return
	}
	if batch {
		c.JSON(http.StatusOK, responses)
		return
	}
	c.JSON(http.StatusOK, responses[0])
}

// HandleStreamableMethodNotAllowed 对未提供独立 SSE 流的 GET /mcp 按协议返回 405。
func (s *Server) HandleStreamableMethodNotAllowed(c *gin.Context) {
	c.Header("Allow", "POST")
	c.JSON(http.StatusMethodNotAllowed, rpcError(nil, -32000, "请使用 POST /mcp 或连接 GET /mcp/sse"))
}

// HandleSSEProbe 兼容部分 IDE 在建立 SSE 前的 HEAD 探活。
func (s *Server) HandleSSEProbe(c *gin.Context) {
	if !s.checkOrigin(c) {
		return
	}
	if _, ok := s.authenticateCaller(c, ""); !ok {
		return
	}
	c.Status(http.StatusOK)
}

// HandleSSEConnect 建立标准 MCP SSE 长连接，不在 URL 中回显明文密钥。
func (s *Server) HandleSSEConnect(c *gin.Context) {
	if !s.checkOrigin(c) {
		return
	}
	caller, ok := s.authenticateCaller(c, "")
	if !ok {
		return
	}

	sess := s.sessions.Create(caller, true)
	defer s.sessions.Remove(sess.ID)

	baseURL := strings.TrimRight(config.AppConfig.Server.PublicBaseURL, "/")
	if baseURL == "" {
		scheme := "http"
		if c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
			scheme = "https"
		}
		baseURL = fmt.Sprintf("%s://%s", scheme, c.Request.Host)
	}
	// 安全约定：仅下发 session_id，不把 access_key 拼入 URL，避免被反代日志记录
	endpointURL := fmt.Sprintf("%s/mcp/message?session_id=%s", baseURL, url.QueryEscape(sess.ID))

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	_, _ = fmt.Fprintf(c.Writer, "event: endpoint\ndata: %s\n\n", endpointURL)
	c.Writer.Flush()

	keepAlive := time.Duration(s.cfg.SSEKeepAliveSeconds) * time.Second
	if keepAlive <= 0 {
		keepAlive = 15 * time.Second
	}
	ticker := time.NewTicker(keepAlive)
	defer ticker.Stop()

	ctx := c.Request.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case payload, open := <-sess.SendCh:
			if !open {
				return
			}
			_, _ = fmt.Fprintf(c.Writer, "event: message\ndata: %s\n\n", payload)
			c.Writer.Flush()
		case <-ticker.C:
			_, _ = fmt.Fprint(c.Writer, ": keep-alive\n\n")
			c.Writer.Flush()
		}
	}
}

// HandleSSEMessage 处理 POST /mcp/message 的 JSON-RPC 请求并写回对应 SSE 通道。
func (s *Server) HandleSSEMessage(c *gin.Context) {
	if !s.checkOrigin(c) {
		return
	}
	sessionID := strings.TrimSpace(c.Query("session_id"))
	if sessionID == "" {
		sessionID = strings.TrimSpace(c.GetHeader("Mcp-Session-Id"))
	}

	caller, ok := s.authenticateCaller(c, sessionID)
	if !ok {
		return
	}
	caller.SessionID = sessionID

	body, err := s.readBody(c)
	if err != nil {
		return
	}

	reqs, batch, err := parseRPCRequests(body)
	if err != nil {
		c.JSON(http.StatusBadRequest, rpcError(nil, -32700, "无效的 JSON-RPC 请求体"))
		return
	}

	var responses []RPCResponse
	for _, req := range reqs {
		resp, isNotify := s.dispatchRPC(caller, req)
		if !isNotify {
			responses = append(responses, resp)
		}
	}
	if len(responses) == 0 {
		c.Status(http.StatusAccepted)
		return
	}

	// 若携带有效 SSE session_id，则优先投递至对应 SSE 通道并返回 202
	if sessionID != "" && len(responses) == 1 {
		if sResp, err := s.sessions.Validate(sessionID, caller.AccessKeyID); err == nil && sResp.SendCh != nil {
			if raw, mErr := json.Marshal(responses[0]); mErr == nil {
				if pErr := s.sessions.PushSSE(sessionID, raw); pErr == nil {
					c.Status(http.StatusAccepted)
					return
				}
			}
		}
	}

	if batch {
		c.JSON(http.StatusOK, responses)
		return
	}
	c.JSON(http.StatusOK, responses[0])
}

// HandleListToolsHTTP 简化 HTTP 端点：GET /mcp/tools。
func (s *Server) HandleListToolsHTTP(c *gin.Context) {
	if !s.checkOrigin(c) {
		return
	}
	caller, ok := s.authenticateCaller(c, "")
	if !ok {
		return
	}
	tools := s.listToolsForCaller(caller)
	c.JSON(http.StatusOK, gin.H{"tools": tools})
}

// HandleCallToolHTTP 简化 HTTP 端点：POST /mcp/call。
func (s *Server) HandleCallToolHTTP(c *gin.Context) {
	if !s.checkOrigin(c) {
		return
	}
	caller, ok := s.authenticateCaller(c, "")
	if !ok {
		return
	}

	var body struct {
		Tool      string                 `json:"tool" binding:"required"`
		Arguments map[string]interface{} `json:"arguments"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数无效: 需要提供 tool 字段"})
		return
	}

	res, err := s.registry.Call(caller, strings.TrimSpace(body.Tool), body.Arguments)
	if err != nil {
		c.JSON(http.StatusOK, toolErrorResult(err.Error()))
		return
	}
	c.JSON(http.StatusOK, toolTextResult(res))
}

func (s *Server) dispatchRPC(caller *CallerContext, req RPCRequest) (RPCResponse, bool) {
	if req.JSONRPC != "" && req.JSONRPC != "2.0" {
		return rpcError(req.ID, -32600, "jsonrpc 必须为 2.0"), false
	}
	if !hasID(req.ID) {
		return RPCResponse{}, true
	}

	params, err := parseParamsObject(req.Params)
	if err != nil {
		return rpcError(req.ID, -32602, "params 必须为对象"), false
	}

	switch req.Method {
	case "initialize":
		ver := LatestProtocolVersion
		if reqVer, _ := params["protocolVersion"].(string); isSupportedProtocolVersion(reqVer) {
			ver = reqVer
		}
		return rpcResult(req.ID, map[string]interface{}{
			"protocolVersion": ver,
			"capabilities": map[string]interface{}{
				"tools":     map[string]interface{}{},
				"resources": map[string]interface{}{},
			},
			"serverInfo": map[string]interface{}{
				"name":    ServerName,
				"version": config.Version,
			},
			"instructions": "Linux SSH/Shell 统一运维 MCP 服务端。请优先调用 list_hosts 获取已授权目标主机，先只读探测确认状态，再执行必要命令；所有远程命令均受权限与安全策略审计。",
		}), false
	case "ping", "notifications/ping":
		return rpcResult(req.ID, map[string]interface{}{}), false
	case "notifications/initialized":
		return rpcResult(req.ID, map[string]interface{}{}), false
	case "resources/list":
		return rpcResult(req.ID, map[string]interface{}{"resources": []interface{}{}}), false
	case "resources/templates/list":
		return rpcResult(req.ID, map[string]interface{}{"resourceTemplates": []interface{}{}}), false
	case "prompts/list":
		return rpcResult(req.ID, map[string]interface{}{"prompts": []interface{}{}}), false
	case "roots/list":
		return rpcResult(req.ID, map[string]interface{}{"roots": []interface{}{}}), false
	case "tools/list":
		return rpcResult(req.ID, map[string]interface{}{"tools": s.listToolsForCaller(caller)}), false
	case "tools/call":
		name, _ := params["name"].(string)
		name = strings.TrimSpace(name)
		if name == "" {
			return rpcResult(req.ID, toolErrorResult("缺少工具名称")), false
		}
		args := map[string]interface{}{}
		if rawArgs, ok := params["arguments"]; ok && rawArgs != nil {
			m, ok := rawArgs.(map[string]interface{})
			if !ok {
				return rpcResult(req.ID, toolErrorResult("arguments 必须为对象")), false
			}
			args = m
		}
		res, callErr := s.registry.Call(caller, name, args)
		if callErr != nil {
			return rpcResult(req.ID, toolErrorResult(callErr.Error())), false
		}
		return rpcResult(req.ID, toolTextResult(res)), false
	default:
		if strings.HasPrefix(req.Method, "notifications/") {
			return rpcResult(req.ID, map[string]interface{}{}), false
		}
		return rpcError(req.ID, -32601, "未知 MCP 方法: "+req.Method), false
	}
}

// listToolsForCaller 按当前访问密钥已授权的主机能力动态过滤 tools/list。
func (s *Server) listToolsForCaller(caller *CallerContext) []ToolDefinition {
	authorized, _ := s.permSvc.ListAuthorizedHosts(caller.AccessKeyID)
	hasHost := len(authorized) > 0
	hasExec := false
	hasSFTPRead := false
	hasSFTPWrite := false
	for _, item := range authorized {
		if item.Permission.AllowExec && item.Permission.PermissionLevel != models.PermLevelReadOnly {
			hasExec = true
		}
		if item.Permission.AllowSFTPRead {
			hasSFTPRead = true
		}
		if item.Permission.AllowSFTPWrite && item.Permission.PermissionLevel != models.PermLevelReadOnly {
			hasSFTPWrite = true
		}
	}

	return s.registry.ListDefinitions(func(req ToolRequirement) bool {
		if !req.RequiresHost {
			return true
		}
		if !hasHost {
			return false
		}
		if req.RequiresSFTPWrite {
			return hasSFTPWrite
		}
		if req.RequiresSFTPRead {
			return hasSFTPRead
		}
		if req.RequiresExec {
			return hasExec
		}
		return true
	})
}

func (s *Server) authenticateCaller(c *gin.Context, sessionID string) (*CallerContext, bool) {
	plainKey := extractAccessKeyFromHeader(c)
	if plainKey == "" {
		c.JSON(http.StatusUnauthorized, rpcError(nil, -32001, "缺少访问密钥（请通过 X-Access-Key 或 Authorization: Bearer 请求头传递）"))
		return nil, false
	}

	key, ipRules, err := s.authSvc.Authenticate(plainKey)
	if err != nil {
		c.JSON(http.StatusUnauthorized, rpcError(nil, -32001, err.Error()))
		return nil, false
	}

	clientIP := security.ExtractClientIP(c.Request)
	allowed, ipErr := security.CheckIPAllowed(clientIP, ipRules)
	if ipErr != nil || !allowed {
		// 安全约定：错误消息中不回显明文 access_key
		c.JSON(http.StatusForbidden, rpcError(nil, -32003, "客户端 IP 不在访问密钥白名单内"))
		return nil, false
	}

	if sessionID != "" {
		if _, sErr := s.sessions.Validate(sessionID, key.ID); sErr != nil {
			c.JSON(http.StatusForbidden, rpcError(nil, -32003, sErr.Error()))
			return nil, false
		}
	}

	return &CallerContext{
		AccessKeyID:      key.ID,
		KeyPrefix:        key.KeyPrefix,
		UserID:           key.UserID,
		ClientIP:         clientIP,
		SessionID:        sessionID,
		RiskCheckEnabled: key.RiskCheckEnabled,
	}, true
}

func (s *Server) checkOrigin(c *gin.Context) bool {
	origin := strings.TrimSpace(c.GetHeader("Origin"))
	if origin == "" || len(s.cfg.AllowedOrigins) == 0 {
		return true
	}
	normalized := normalizeOrigin(origin)
	for _, allowed := range s.cfg.AllowedOrigins {
		if normalizeOrigin(allowed) == normalized {
			return true
		}
	}
	c.JSON(http.StatusForbidden, rpcError(nil, -32000, "Origin 不在 MCP 允许列表中"))
	return false
}

func (s *Server) readBody(c *gin.Context) ([]byte, error) {
	limit := s.cfg.MaxBodyBytes
	if limit <= 0 {
		limit = 1 << 20
	}
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, limit+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, rpcError(nil, -32700, "无法读取请求体"))
		return nil, err
	}
	if int64(len(body)) > limit {
		c.JSON(http.StatusRequestEntityTooLarge, rpcError(nil, -32700, "请求体超出大小限制"))
		return nil, errors.New("body too large")
	}
	return body, nil
}

func extractAccessKeyFromHeader(c *gin.Context) string {
	if k := strings.TrimSpace(c.GetHeader("X-Access-Key")); k != "" {
		return k
	}
	auth := strings.TrimSpace(c.GetHeader("Authorization"))
	if len(auth) > 7 && strings.EqualFold(auth[:7], "bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

func isSupportedProtocolVersion(v string) bool {
	switch strings.TrimSpace(v) {
	case "2024-11-05", "2025-03-26", LatestProtocolVersion:
		return true
	default:
		return false
	}
}

func normalizeOrigin(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return ""
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return ""
	}
	host := strings.ToLower(u.Host)
	if scheme == "http" {
		host = strings.TrimSuffix(host, ":80")
	} else if scheme == "https" {
		host = strings.TrimSuffix(host, ":443")
	}
	return scheme + "://" + host
}

func parseRPCRequests(body []byte) ([]RPCRequest, bool, error) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return nil, false, errors.New("empty body")
	}
	if trimmed[0] == '[' {
		var reqs []RPCRequest
		if err := json.Unmarshal(trimmed, &reqs); err != nil || len(reqs) == 0 {
			return nil, true, errors.New("invalid batch json-rpc")
		}
		return reqs, true, nil
	}
	var req RPCRequest
	if err := json.Unmarshal(trimmed, &req); err != nil {
		return nil, false, err
	}
	return []RPCRequest{req}, false, nil
}

func parseParamsObject(raw json.RawMessage) (map[string]interface{}, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return map[string]interface{}{}, nil
	}
	var m map[string]interface{}
	if err := json.Unmarshal(trimmed, &m); err != nil {
		return nil, err
	}
	if m == nil {
		return map[string]interface{}{}, nil
	}
	return m, nil
}

func hasID(id json.RawMessage) bool {
	trimmed := bytes.TrimSpace(id)
	return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null"))
}

func normalizeID(id json.RawMessage) json.RawMessage {
	if !hasID(id) {
		return json.RawMessage("null")
	}
	return id
}

func rpcResult(id json.RawMessage, result interface{}) RPCResponse {
	return RPCResponse{
		JSONRPC: "2.0",
		ID:      normalizeID(id),
		Result:  result,
	}
}

func rpcError(id json.RawMessage, code int, message string) RPCResponse {
	return RPCResponse{
		JSONRPC: "2.0",
		ID:      normalizeID(id),
		Error: &RPCError{
			Code:    code,
			Message: message,
		},
	}
}

func toolTextResult(payload interface{}) ToolCallResult {
	encoded, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return toolErrorResult("结果序列化失败")
	}
	return ToolCallResult{
		Content: []ContentItem{{Type: "text", Text: string(encoded)}},
	}
}

func toolErrorResult(message string) ToolCallResult {
	return ToolCallResult{
		Content: []ContentItem{{Type: "text", Text: "Error: " + message}},
		IsError: true,
	}
}
