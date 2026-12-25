package security

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/redgreat/shell_mcp_server/internal/models"
)

// CommandAssessment Shell 命令安全审查结果。
type CommandAssessment struct {
	Allowed      bool     `json:"allowed"`
	RiskLevel    string   `json:"risk_level"` // low | medium | high | critical
	Category     string   `json:"category"`   // read_only | normal | dangerous
	Reason       string   `json:"reason"`
	MatchedRules []string `json:"matched_rules,omitempty"`
}

var (
	// 内置高危/破坏性命令模式（即使未配置自定义规则也强制识别）
	builtinDangerousPatterns = []struct {
		name      string
		re        *regexp.Regexp
		riskLevel string
	}{
		{"禁止删除系统根目录", regexp.MustCompile(`(?i)\brm\s+(-[a-zA-Z]*r[a-zA-Z]*f[a-zA-Z]*|-[a-zA-Z]*f[a-zA-Z]*r[a-zA-Z]*)\s+(/|/\*|--no-preserve-root)`), "critical"},
		{"禁止格式化文件系统", regexp.MustCompile(`(?i)\bmkfs(\.[a-z0-9]+)?\b`), "critical"},
		{"禁止块设备直接覆写", regexp.MustCompile(`(?i)\bdd\s+.*\bof=/dev/`), "critical"},
		{"禁止 Fork 炸弹", regexp.MustCompile(`:\(\)\s*\{\s*:\s*\|\s*:\s*&\s*\}\s*;\s*:`), "critical"},
		{"禁止关机或重启", regexp.MustCompile(`(?i)\b(shutdown|poweroff|halt|reboot|init\s+0|init\s+6)\b`), "high"},
		{"禁止反弹 Shell 管道", regexp.MustCompile(`(?i)(/dev/tcp/|nc\s+.*-e\s+/bin/(ba)?sh|bash\s+-i\s+>&)`), "critical"},
		{"禁止覆写关键系统目录权限", regexp.MustCompile(`(?i)\bchmod\s+(-R\s+)?777\s+/\s*$`), "critical"},
	}

	// 只读探测类安全命令前缀（用于 read_only 档位识别）
	readOnlyCommandPrefixes = []string{
		"uname", "hostname", "uptime", "whoami", "id", "pwd", "date",
		"df", "du", "free", "top -b -n", "ps", "ip addr", "ip route",
		"ss ", "netstat", "cat ", "head ", "tail ", "less ", "wc ",
		"ls", "ll ", "stat ", "file ", "which ", "whereis ", "env",
		"printenv", "systemctl status", "journalctl", "docker ps",
		"docker stats --no-stream", "kubectl get", "git status",
		"git log", "git diff", "grep ", "awk ", "hostnamectl",
	}
)

// AssessCommand 按「主机权限策略 + 全局安全规则 + 内置高危检测」审查待执行 Shell 命令。
func AssessCommand(
	command string,
	perm *models.HostPermission,
	globalRules []models.GlobalSecurityRule,
	riskCheckEnabled bool,
) CommandAssessment {
	trimmed := strings.TrimSpace(command)
	if trimmed == "" {
		return CommandAssessment{
			Allowed:   false,
			RiskLevel: "low",
			Category:  "normal",
			Reason:    "执行命令不能为空",
		}
	}

	normalized := strings.ToLower(trimmed)
	isReadOnly := isReadOnlyCommand(normalized)

	assessment := CommandAssessment{
		Allowed:   true,
		RiskLevel: "low",
		Category:  "normal",
		Reason:    "通过安全策略校验",
	}
	if isReadOnly {
		assessment.Category = "read_only"
	}

	// 1. 基础权限档位判断
	if perm != nil {
		switch perm.PermissionLevel {
		case models.PermLevelReadOnly:
			if !isReadOnly {
				return CommandAssessment{
					Allowed:   false,
					RiskLevel: "medium",
					Category:  "normal",
					Reason:    "当前密钥对该主机仅有只读权限（read_only），仅允许只读探测类命令",
				}
			}
		case models.PermLevelRestrictedExec:
			if !perm.AllowExec && !isReadOnly {
				return CommandAssessment{
					Allowed:   false,
					RiskLevel: "medium",
					Category:  "normal",
					Reason:    "当前密钥未开启命令执行权限（allow_exec=false）",
				}
			}
		case models.PermLevelFullExec:
			if !perm.AllowExec && !isReadOnly {
				return CommandAssessment{
					Allowed:   false,
					RiskLevel: "medium",
					Category:  "normal",
					Reason:    "当前密钥未开启命令执行权限（allow_exec=false）",
				}
			}
		default:
			if !isReadOnly {
				return CommandAssessment{
					Allowed:   false,
					RiskLevel: "medium",
					Category:  "normal",
					Reason:    "未知权限档位，已拒绝执行",
				}
			}
		}

		// 2. 主机级命令黑名单
		for _, deny := range perm.CommandDenylist {
			deny = strings.TrimSpace(deny)
			if deny != "" && strings.Contains(normalized, strings.ToLower(deny)) {
				return CommandAssessment{
					Allowed:      false,
					RiskLevel:    "high",
					Category:     "dangerous",
					Reason:       fmt.Sprintf("命令命中主机黑名单规则: %s", deny),
					MatchedRules: append(assessment.MatchedRules, "host_deny:"+deny),
				}
			}
		}

		// 3. 主机级命令白名单（若配置了非空白名单，则必须命中其中一条）
		if len(perm.CommandAllowlist) > 0 && !isReadOnly {
			matched := false
			for _, allow := range perm.CommandAllowlist {
				allow = strings.TrimSpace(allow)
				if allow != "" && strings.HasPrefix(normalized, strings.ToLower(allow)) {
					matched = true
					break
				}
			}
			if !matched {
				return CommandAssessment{
					Allowed:   false,
					RiskLevel: "medium",
					Category:  "normal",
					Reason:    "当前主机配置了命令白名单，待执行命令未命中任何允许前缀",
				}
			}
		}
	}

	// 4. 内置高危命令检测
	if riskCheckEnabled {
		for _, bp := range builtinDangerousPatterns {
			if bp.re.MatchString(trimmed) {
				assessment.Category = "dangerous"
				assessment.RiskLevel = bp.riskLevel
				assessment.MatchedRules = append(assessment.MatchedRules, bp.name)
				// 即使是 full_exec 档，未显式开启 allow_dangerous 也强制拦截
				allowDangerous := perm != nil && perm.AllowDangerous && perm.PermissionLevel == models.PermLevelFullExec
				if !allowDangerous {
					return CommandAssessment{
						Allowed:      false,
						RiskLevel:    bp.riskLevel,
						Category:     "dangerous",
						Reason:       "命中内置高危命令拦截规则：" + bp.name,
						MatchedRules: assessment.MatchedRules,
					}
				}
			}
		}

		// 5. 全局安全策略表规则
		for _, rule := range globalRules {
			if rule.Status != 1 {
				continue
			}
			matched := matchRule(trimmed, normalized, rule.Pattern, rule.MatchMode)
			if !matched {
				continue
			}
			assessment.MatchedRules = append(assessment.MatchedRules, rule.Name)
			if rule.RuleType == "deny" {
				assessment.Category = "dangerous"
				if riskRank(rule.RiskLevel) > riskRank(assessment.RiskLevel) {
					assessment.RiskLevel = rule.RiskLevel
				}
				if rule.Action == "block" {
					return CommandAssessment{
						Allowed:      false,
						RiskLevel:    rule.RiskLevel,
						Category:     "dangerous",
						Reason:       fmt.Sprintf("命中全局安全拦截规则「%s」: %s", rule.Name, rule.Description),
						MatchedRules: assessment.MatchedRules,
					}
				}
			}
		}
	}

	return assessment
}

// ValidateRemotePath 校验远程 SFTP/文件路径是否落在授权目录前缀内，防止路径穿越。
func ValidateRemotePath(targetPath string, allowedPrefixes []string) (string, error) {
	trimmed := strings.TrimSpace(targetPath)
	if trimmed == "" {
		return "", fmt.Errorf("远程路径不能为空")
	}
	if !strings.HasPrefix(trimmed, "/") {
		return "", fmt.Errorf("远程路径必须为绝对路径（以 / 开头）: %s", trimmed)
	}
	cleaned := path.Clean(trimmed)
	if len(allowedPrefixes) == 0 {
		return cleaned, nil
	}
	for _, prefix := range allowedPrefixes {
		p := path.Clean(strings.TrimSpace(prefix))
		if p == "" {
			continue
		}
		if cleaned == p || strings.HasPrefix(cleaned, p+"/") {
			return cleaned, nil
		}
	}
	return "", fmt.Errorf("目标路径 %s 不在允许目录范围内", cleaned)
}

func isReadOnlyCommand(normalized string) bool {
	// 含管道串联写操作或重定向写入时不视为只读
	if strings.Contains(normalized, ">") && !strings.Contains(normalized, "2>&1") {
		return false
	}
	if strings.Contains(normalized, ";") || strings.Contains(normalized, "&&") || strings.Contains(normalized, "||") {
		return false
	}
	for _, prefix := range readOnlyCommandPrefixes {
		if strings.HasPrefix(normalized, prefix) {
			return true
		}
	}
	return false
}

func matchRule(rawCmd, lowerCmd, pattern, mode string) bool {
	p := strings.TrimSpace(pattern)
	if p == "" {
		return false
	}
	if mode == "regex" {
		re, err := regexp.Compile("(?i)" + p)
		if err != nil {
			return false
		}
		return re.MatchString(rawCmd)
	}
	return strings.HasPrefix(lowerCmd, strings.ToLower(p))
}

func riskRank(level string) int {
	switch level {
	case "critical":
		return 4
	case "high":
		return 3
	case "medium":
		return 2
	default:
		return 1
	}
}
