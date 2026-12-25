package mcp

import (
	"errors"

	"github.com/redgreat/shell_mcp_server/internal/services"
)

// RegisterDefaultTools 向统一注册中心注册面向 Linux SSH/Shell 运维的 MCP 工具集。
// 所有传输协议（Streamable HTTP / SSE / 简化 HTTP）共享此处唯一注册定义。
func RegisterDefaultTools(registry *ToolRegistry, execSvc *services.SSHExecService, permSvc *services.PermissionService, auditSvc *services.AuditService) {
	registry.Register(RegisteredTool{
		Definition: ToolDefinition{
			Name:        "list_hosts",
			Description: "列出当前访问密钥被授权访问的目标 Linux 主机及其权限档位（只读/受限执行/完整执行）。",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		Requirement: ToolRequirement{ReadOnlyAllowed: true},
		Handler: func(caller *CallerContext, args map[string]interface{}) (interface{}, error) {
			return permSvc.ListAuthorizedHosts(caller.AccessKeyID)
		},
	})

	registry.Register(RegisteredTool{
		Definition: ToolDefinition{
			Name:        "get_host_info",
			Description: "获取指定目标 Linux 主机的基本信息与当前访问密钥的权限策略。",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"host_id":   map[string]interface{}{"type": "integer", "description": "目标主机 ID"},
					"host_name": map[string]interface{}{"type": "string", "description": "目标主机名称（与 host_id 二选一）"},
				},
			},
		},
		Requirement: ToolRequirement{RequiresHost: true, ReadOnlyAllowed: true},
		Handler: func(caller *CallerContext, args map[string]interface{}) (interface{}, error) {
			hostID, hostName := extractHostTarget(args)
			if hostID == 0 && hostName == "" {
				return nil, errors.New("必须提供 host_id 或 host_name")
			}
			hosts, err := permSvc.ListAuthorizedHosts(caller.AccessKeyID)
			if err != nil {
				return nil, err
			}
			for _, item := range hosts {
				if (hostID > 0 && item.Host.ID == hostID) || (hostName != "" && item.Host.Name == hostName) {
					return item, nil
				}
			}
			return nil, errors.New("未找到该目标主机，或当前访问密钥未获授权")
		},
	})

	registry.Register(RegisteredTool{
		Definition: ToolDefinition{
			Name:        "check_host_health",
			Description: "对已授权的目标 Linux 主机执行 SSH 连通性检查并返回主机名与系统摘要。",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"host_id":   map[string]interface{}{"type": "integer", "description": "目标主机 ID"},
					"host_name": map[string]interface{}{"type": "string", "description": "目标主机名称（与 host_id 二选一）"},
				},
			},
		},
		Requirement: ToolRequirement{RequiresHost: true, ReadOnlyAllowed: true},
		Handler: func(caller *CallerContext, args map[string]interface{}) (interface{}, error) {
			hostID, hostName := extractHostTarget(args)
			return execSvc.CheckHostHealth(toServiceCaller(caller), hostID, hostName)
		},
	})

	registry.Register(RegisteredTool{
		Definition: ToolDefinition{
			Name:        "exec_shell",
			Description: "通过 SSH 远程登录到目标 Linux 主机执行单条非交互式 Shell 命令。命令将经过主机权限与安全策略审查，输出自动脱敏并记录审计日志。",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"host_id":     map[string]interface{}{"type": "integer", "description": "目标主机 ID"},
					"host_name":   map[string]interface{}{"type": "string", "description": "目标主机名称（与 host_id 二选一）"},
					"command":     map[string]interface{}{"type": "string", "description": "待执行的 Linux Shell 命令"},
					"workdir":     map[string]interface{}{"type": "string", "description": "可选的工作目录绝对路径"},
					"timeout_sec": map[string]interface{}{"type": "integer", "description": "可选超时时间（秒）"},
				},
				"required": []string{"command"},
			},
		},
		Requirement: ToolRequirement{RequiresHost: true, ReadOnlyAllowed: true},
		Handler: func(caller *CallerContext, args map[string]interface{}) (interface{}, error) {
			hostID, hostName := extractHostTarget(args)
			command, _ := args["command"].(string)
			workdir, _ := args["workdir"].(string)
			timeoutSec := extractInt(args["timeout_sec"])
			return execSvc.ExecShell(services.ExecShellRequest{
				Caller:     toServiceCaller(caller),
				HostID:     hostID,
				HostName:   hostName,
				Command:    command,
				Workdir:    workdir,
				TimeoutSec: timeoutSec,
			})
		},
	})

	registry.Register(RegisteredTool{
		Definition: ToolDefinition{
			Name:        "read_remote_file",
			Description: "通过 SFTP 读取目标 Linux 主机授权目录内的文本文件内容（需要主机授权开启 allow_sftp_read）。",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"host_id":     map[string]interface{}{"type": "integer", "description": "目标主机 ID"},
					"host_name":   map[string]interface{}{"type": "string", "description": "目标主机名称（与 host_id 二选一）"},
					"remote_path": map[string]interface{}{"type": "string", "description": "远程文件绝对路径"},
				},
				"required": []string{"remote_path"},
			},
		},
		Requirement: ToolRequirement{RequiresHost: true, RequiresSFTPRead: true},
		Handler: func(caller *CallerContext, args map[string]interface{}) (interface{}, error) {
			hostID, hostName := extractHostTarget(args)
			remotePath, _ := args["remote_path"].(string)
			return execSvc.ReadRemoteFile(toServiceCaller(caller), hostID, hostName, remotePath)
		},
	})

	registry.Register(RegisteredTool{
		Definition: ToolDefinition{
			Name:        "write_remote_file",
			Description: "通过 SFTP 写入目标 Linux 主机授权目录内的文件内容（需要主机授权开启 allow_sftp_write）。",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"host_id":     map[string]interface{}{"type": "integer", "description": "目标主机 ID"},
					"host_name":   map[string]interface{}{"type": "string", "description": "目标主机名称（与 host_id 二选一）"},
					"remote_path": map[string]interface{}{"type": "string", "description": "远程文件绝对路径"},
					"content":     map[string]interface{}{"type": "string", "description": "待写入的文件内容"},
				},
				"required": []string{"remote_path", "content"},
			},
		},
		Requirement: ToolRequirement{RequiresHost: true, RequiresSFTPWrite: true},
		Handler: func(caller *CallerContext, args map[string]interface{}) (interface{}, error) {
			hostID, hostName := extractHostTarget(args)
			remotePath, _ := args["remote_path"].(string)
			content, _ := args["content"].(string)
			return execSvc.WriteRemoteFile(toServiceCaller(caller), hostID, hostName, remotePath, content)
		},
	})

	registry.Register(RegisteredTool{
		Definition: ToolDefinition{
			Name:        "get_recent_audit_logs",
			Description: "查询当前访问密钥最近的远程命令执行与拦截审计记录。",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"limit": map[string]interface{}{"type": "integer", "description": "返回条数上限，默认 20"},
				},
			},
		},
		Requirement: ToolRequirement{ReadOnlyAllowed: true},
		Handler: func(caller *CallerContext, args map[string]interface{}) (interface{}, error) {
			limit := extractInt(args["limit"])
			if limit <= 0 || limit > 100 {
				limit = 20
			}
			items, total, err := auditSvc.ListAuditLogs(services.AuditLogFilter{
				Page:        1,
				PageSize:    limit,
				AccessKeyID: caller.AccessKeyID,
			})
			if err != nil {
				return nil, err
			}
			return map[string]interface{}{
				"total": total,
				"items": items,
			}, nil
		},
	})
}

func toServiceCaller(c *CallerContext) *services.MCPCallerIdentity {
	return &services.MCPCallerIdentity{
		AccessKeyID:      c.AccessKeyID,
		KeyPrefix:        c.KeyPrefix,
		UserID:           c.UserID,
		ClientIP:         c.ClientIP,
		SessionID:        c.SessionID,
		RiskCheckEnabled: c.RiskCheckEnabled,
	}
}

func extractHostTarget(args map[string]interface{}) (uint, string) {
	var id uint
	switch v := args["host_id"].(type) {
	case float64:
		if v > 0 {
			id = uint(v)
		}
	case int:
		if v > 0 {
			id = uint(v)
		}
	case int64:
		if v > 0 {
			id = uint(v)
		}
	}
	name, _ := args["host_name"].(string)
	return id, name
}

func extractInt(v interface{}) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	default:
		return 0
	}
}
