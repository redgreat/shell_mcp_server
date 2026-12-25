package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redgreat/shell_mcp_server/internal/config"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/security"
	"github.com/redgreat/shell_mcp_server/internal/sshclient"
	"golang.org/x/crypto/ssh"
)

// SSHExecService 编排 MCP → 鉴权 → 主机授权 → 命令安全审查 → SSH 执行 → 输出脱敏 → 审计落库的完整链路。
type SSHExecService struct {
	hosts   *HostService
	perms   *PermissionService
	audits  *AuditService
	sshPool *sshclient.Pool
}

func NewSSHExecService(hosts *HostService, perms *PermissionService, audits *AuditService, sshPool *sshclient.Pool) *SSHExecService {
	return &SSHExecService{
		hosts:   hosts,
		perms:   perms,
		audits:  audits,
		sshPool: sshPool,
	}
}

type ExecShellRequest struct {
	Caller           *MCPCallerIdentity
	HostID           uint
	HostName         string
	Command          string
	Workdir          string
	TimeoutSec       int
}

type MCPCallerIdentity struct {
	AccessKeyID      uint
	KeyPrefix        string
	UserID           *uint
	ClientIP         string
	SessionID        string
	RiskCheckEnabled bool
}

type ExecShellResponse struct {
	HostID      uint   `json:"host_id"`
	HostName    string `json:"host_name"`
	Command     string `json:"command"`
	Workdir     string `json:"workdir"`
	Stdout      string `json:"stdout"`
	Stderr      string `json:"stderr"`
	ExitCode    int    `json:"exit_code"`
	DurationMS  int64  `json:"duration_ms"`
	RiskLevel   string `json:"risk_level"`
	Truncated   bool   `json:"truncated"`
	TimedOut    bool   `json:"timed_out"`
}

// ExecShell 在目标 Linux 主机上执行 Shell 命令，全程执行权限校验、安全审查与审计记录。
func (s *SSHExecService) ExecShell(req ExecShellRequest) (*ExecShellResponse, error) {
	start := time.Now()
	host, perm, err := s.resolveAuthorizedHost(req.Caller.AccessKeyID, req.HostID, req.HostName)
	if err != nil {
		s.writeAudit(req.Caller, nil, "", "exec_shell", req.Command, req.Workdir, nil, "", "", start, "blocked", "medium", err.Error(), err.Error())
		return nil, err
	}

	// 命令安全审查（主机权限 + 内置高危拦截 + 全局规则）
	globalRules, _ := s.perms.ListActiveSecurityRules()
	assessment := security.AssessCommand(req.Command, perm, globalRules, req.Caller.RiskCheckEnabled)
	if !assessment.Allowed {
		hid := host.ID
		s.writeAudit(req.Caller, &hid, host.Name, "exec_shell", req.Command, req.Workdir, nil, "", "", start, "blocked", assessment.RiskLevel, assessment.Reason, assessment.Reason)
		return nil, fmt.Errorf("命令已被安全策略拦截: %s", assessment.Reason)
	}

	// 组装 SSH 连接（优先复用连接池）
	client, release, err := s.acquireClient(host)
	if err != nil {
		hid := host.ID
		s.writeAudit(req.Caller, &hid, host.Name, "exec_shell", req.Command, req.Workdir, nil, "", "", start, "failed", assessment.RiskLevel, "", err.Error())
		return nil, err
	}
	var execErr error
	defer func() {
		release(execErr == nil)
	}()

	workdir := strings.TrimSpace(req.Workdir)
	if workdir == "" {
		workdir = host.DefaultWorkdir
	}
	timeoutSec := req.TimeoutSec
	if timeoutSec <= 0 {
		timeoutSec = perm.MaxTimeoutSec
	}
	if timeoutSec <= 0 {
		timeoutSec = host.DefaultTimeoutSec
	}
	if maxSec := config.AppConfig.SSH.MaxExecTimeoutSecs; maxSec > 0 && timeoutSec > maxSec {
		timeoutSec = maxSec
	}

	execRes, runErr := sshclient.ExecCommand(client, sshclient.ExecOptions{
		Command:   req.Command,
		Workdir:   workdir,
		Timeout:   time.Duration(timeoutSec) * time.Second,
		MaxOutput: config.AppConfig.SSH.MaxOutputBytes,
	})
	execErr = runErr

	// 敏感信息脱敏 + 长度截断
	safeStdout, trunc1 := security.TruncateOutput(security.MaskSensitiveOutput(execRes.Stdout), config.AppConfig.SSH.MaxOutputBytes)
	safeStderr, trunc2 := security.TruncateOutput(security.MaskSensitiveOutput(execRes.Stderr), config.AppConfig.SSH.MaxOutputBytes)
	dur := time.Since(start).Milliseconds()

	exitCode := execRes.ExitCode
	status := "success"
	errMsg := ""
	if execErr != nil {
		status = "failed"
		errMsg = execErr.Error()
	}

	hid := host.ID
	s.writeAudit(req.Caller, &hid, host.Name, "exec_shell", req.Command, workdir, &exitCode, safeStdout, safeStderr, start, status, assessment.RiskLevel, "", errMsg)

	if execErr != nil {
		return &ExecShellResponse{
			HostID:     host.ID,
			HostName:   host.Name,
			Command:    req.Command,
			Workdir:    workdir,
			Stdout:     safeStdout,
			Stderr:     safeStderr,
			ExitCode:   execRes.ExitCode,
			DurationMS: dur,
			RiskLevel:  assessment.RiskLevel,
			Truncated:  trunc1 || trunc2,
			TimedOut:   execRes.TimedOut,
		}, execErr
	}

	return &ExecShellResponse{
		HostID:     host.ID,
		HostName:   host.Name,
		Command:    req.Command,
		Workdir:    workdir,
		Stdout:     safeStdout,
		Stderr:     safeStderr,
		ExitCode:   execRes.ExitCode,
		DurationMS: dur,
		RiskLevel:  assessment.RiskLevel,
		Truncated:  trunc1 || trunc2,
		TimedOut:   execRes.TimedOut,
	}, nil
}

// CheckHostHealth 探测已授权目标主机的 SSH 连通性。
func (s *SSHExecService) CheckHostHealth(caller *MCPCallerIdentity, hostID uint, hostName string) (*HostTestResult, error) {
	start := time.Now()
	host, _, err := s.resolveAuthorizedHost(caller.AccessKeyID, hostID, hostName)
	if err != nil {
		s.writeAudit(caller, nil, hostName, "check_host_health", "", "", nil, "", "", start, "blocked", "low", err.Error(), err.Error())
		return nil, err
	}
	params, err := s.hosts.DecryptConnectParams(host)
	if err != nil {
		return nil, err
	}
	hostname, fp, latency, testErr := sshclient.TestConnection(params)
	hid := host.ID
	if testErr != nil {
		s.writeAudit(caller, &hid, host.Name, "check_host_health", "ssh ping", "", nil, "", "", start, "failed", "low", "", testErr.Error())
		return &HostTestResult{
			OK:                 false,
			HostKeyFingerprint: fp,
			LatencyMS:          latency.Milliseconds(),
			Message:            testErr.Error(),
		}, nil
	}
	s.writeAudit(caller, &hid, host.Name, "check_host_health", "ssh ping", "", nil, hostname, "", start, "success", "low", "", "")
	return &HostTestResult{
		OK:                 true,
		Hostname:           hostname,
		HostKeyFingerprint: fp,
		LatencyMS:          latency.Milliseconds(),
		Message:            "SSH 连接正常",
	}, nil
}

// ReadRemoteFile 通过 SFTP 读取目标机器授权目录内的文件。
func (s *SSHExecService) ReadRemoteFile(caller *MCPCallerIdentity, hostID uint, hostName, remotePath string) (map[string]interface{}, error) {
	start := time.Now()
	host, perm, err := s.resolveAuthorizedHost(caller.AccessKeyID, hostID, hostName)
	if err != nil {
		return nil, err
	}
	if !perm.AllowSFTPRead {
		hid := host.ID
		reason := "当前访问密钥对该主机未开启 SFTP 文件读取权限（allow_sftp_read=false）"
		s.writeAudit(caller, &hid, host.Name, "read_remote_file", "read "+remotePath, "", nil, "", "", start, "blocked", "medium", reason, reason)
		return nil, errors.New(reason)
	}
	cleanPath, err := security.ValidateRemotePath(remotePath, perm.AllowedPaths)
	if err != nil {
		hid := host.ID
		s.writeAudit(caller, &hid, host.Name, "read_remote_file", "read "+remotePath, "", nil, "", "", start, "blocked", "high", err.Error(), err.Error())
		return nil, err
	}

	client, release, err := s.acquireClient(host)
	if err != nil {
		return nil, err
	}
	defer release(true)

	content, err := sshclient.ReadFile(client, cleanPath, int64(config.AppConfig.SSH.MaxOutputBytes))
	hid := host.ID
	if err != nil {
		s.writeAudit(caller, &hid, host.Name, "read_remote_file", "read "+cleanPath, "", nil, "", "", start, "failed", "low", "", err.Error())
		return nil, err
	}
	safeContent := security.MaskSensitiveOutput(content)
	s.writeAudit(caller, &hid, host.Name, "read_remote_file", "read "+cleanPath, "", nil, fmt.Sprintf("read %d bytes", len(safeContent)), "", start, "success", "low", "", "")
	return map[string]interface{}{
		"host_id":   host.ID,
		"host_name": host.Name,
		"path":      cleanPath,
		"content":   safeContent,
	}, nil
}

// WriteRemoteFile 通过 SFTP 写入目标机器授权目录内的文件。
func (s *SSHExecService) WriteRemoteFile(caller *MCPCallerIdentity, hostID uint, hostName, remotePath, content string) (map[string]interface{}, error) {
	start := time.Now()
	host, perm, err := s.resolveAuthorizedHost(caller.AccessKeyID, hostID, hostName)
	if err != nil {
		return nil, err
	}
	if !perm.AllowSFTPWrite || perm.PermissionLevel == models.PermLevelReadOnly {
		hid := host.ID
		reason := "当前访问密钥对该主机未开启 SFTP 文件写入权限（allow_sftp_write=false）"
		s.writeAudit(caller, &hid, host.Name, "write_remote_file", "write "+remotePath, "", nil, "", "", start, "blocked", "high", reason, reason)
		return nil, errors.New(reason)
	}
	cleanPath, err := security.ValidateRemotePath(remotePath, perm.AllowedPaths)
	if err != nil {
		hid := host.ID
		s.writeAudit(caller, &hid, host.Name, "write_remote_file", "write "+remotePath, "", nil, "", "", start, "blocked", "high", err.Error(), err.Error())
		return nil, err
	}

	client, release, err := s.acquireClient(host)
	if err != nil {
		return nil, err
	}
	defer release(true)

	hid := host.ID
	if err := sshclient.WriteFile(client, cleanPath, []byte(content)); err != nil {
		s.writeAudit(caller, &hid, host.Name, "write_remote_file", "write "+cleanPath, "", nil, "", "", start, "failed", "high", "", err.Error())
		return nil, err
	}
	s.writeAudit(caller, &hid, host.Name, "write_remote_file", "write "+cleanPath, "", nil, fmt.Sprintf("wrote %d bytes", len(content)), "", start, "success", "high", "", "")
	return map[string]interface{}{
		"host_id":   host.ID,
		"host_name": host.Name,
		"path":      cleanPath,
		"bytes":     len(content),
		"message":   "写入成功",
	}, nil
}

func (s *SSHExecService) resolveAuthorizedHost(accessKeyID, hostID uint, hostName string) (*models.SSHHost, *models.HostPermission, error) {
	var host *models.SSHHost
	var err error
	if hostID > 0 {
		host, err = s.hosts.GetByID(hostID)
	} else if strings.TrimSpace(hostName) != "" {
		var h models.SSHHost
		if dbErr := s.hosts.db.Where("name = ?", strings.TrimSpace(hostName)).First(&h).Error; dbErr != nil {
			return nil, nil, errors.New("未找到指定名称的目标主机")
		}
		host = &h
	} else {
		return nil, nil, errors.New("必须提供 host_id 或 host_name")
	}
	if err != nil {
		return nil, nil, err
	}
	if host.Status != 1 {
		return nil, nil, errors.New("目标主机已停用")
	}
	perm, err := s.perms.GetHostPermission(accessKeyID, host.ID)
	if err != nil {
		return nil, nil, err
	}
	return host, perm, nil
}

func (s *SSHExecService) acquireClient(host *models.SSHHost) (*ssh.Client, func(reuse bool), error) {
	if s.sshPool != nil {
		if cached := s.sshPool.Get(host.ID); cached != nil {
			return cached, func(reuse bool) {
				if reuse {
					s.sshPool.Put(host.ID, cached)
				} else {
					_ = cached.Close()
					s.sshPool.Invalidate(host.ID)
				}
			}, nil
		}
	}
	params, err := s.hosts.DecryptConnectParams(host)
	if err != nil {
		return nil, nil, err
	}
	client, _, err := sshclient.Dial(params)
	if err != nil {
		return nil, nil, err
	}
	return client, func(reuse bool) {
		if reuse && s.sshPool != nil {
			s.sshPool.Put(host.ID, client)
		} else {
			_ = client.Close()
		}
	}, nil
}

func (s *SSHExecService) writeAudit(
	caller *MCPCallerIdentity,
	hostID *uint,
	hostName, toolName, command, workdir string,
	exitCode *int,
	stdout, stderr string,
	start time.Time,
	status, riskLevel, blockedReason, errMsg string,
) {
	var keyID *uint
	var keyPrefix string
	var uid *uint
	var ip, sessID string
	if caller != nil {
		id := caller.AccessKeyID
		keyID = &id
		keyPrefix = caller.KeyPrefix
		uid = caller.UserID
		ip = caller.ClientIP
		sessID = caller.SessionID
	}
	stdoutPreview, _ := security.TruncateOutput(stdout, 4000)
	stderrPreview, _ := security.TruncateOutput(stderr, 4000)

	s.audits.RecordAuditLog(models.AuditLog{
		AccessKeyID:   keyID,
		KeyPrefix:     keyPrefix,
		UserID:        uid,
		ClientIP:      ip,
		SessionID:     sessID,
		HostID:        hostID,
		HostName:      hostName,
		ToolName:      toolName,
		Command:       command,
		Workdir:       workdir,
		ExitCode:      exitCode,
		StdoutPreview: stdoutPreview,
		StderrPreview: stderrPreview,
		DurationMS:    int(time.Since(start).Milliseconds()),
		Status:        status,
		RiskLevel:     riskLevel,
		BlockedReason: blockedReason,
		ErrorMessage:  errMsg,
	})
}
