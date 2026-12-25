package mcp

import "encoding/json"

const (
	LatestProtocolVersion  = "2025-06-18"
	DefaultProtocolVersion = "2024-11-05"
	ServerName             = "shell-mcp-server"
)

// CallerContext 经认证后的 MCP 调用方上下文。
type CallerContext struct {
	AccessKeyID      uint
	KeyPrefix        string
	UserID           *uint
	ClientIP         string
	SessionID        string
	RiskCheckEnabled bool
}

// ToolRequirement 工具级权限需求，用于 tools/list 过滤与 tools/call 预检。
type ToolRequirement struct {
	RequiresHost      bool // 是否需要指定目标主机并做主机级授权
	RequiresExec      bool // 是否需要命令执行权限
	RequiresSFTPRead  bool // 是否需要 SFTP 读取权限
	RequiresSFTPWrite bool // 是否需要 SFTP 写入权限
	ReadOnlyAllowed   bool // 只读权限主机是否允许调用
}

// ToolDefinition MCP 标准工具元数据。
type ToolDefinition struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

// ToolHandler 工具执行函数签名。
type ToolHandler func(ctx *CallerContext, args map[string]interface{}) (interface{}, error)

// RegisteredTool 注册在统一注册中心内的工具项。
type RegisteredTool struct {
	Definition  ToolDefinition
	Requirement ToolRequirement
	Handler     ToolHandler
}

// RPCRequest JSON-RPC 2.0 请求体。
type RPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// RPCError JSON-RPC 2.0 错误对象。
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// RPCResponse JSON-RPC 2.0 响应体。
type RPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  interface{}     `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// ContentItem MCP 工具返回内容片段。
type ContentItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ToolCallResult MCP tools/call 标准返回结构。
type ToolCallResult struct {
	Content []ContentItem `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}
