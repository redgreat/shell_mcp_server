package security

import "regexp"

var sensitiveOutputPatterns = []struct {
	re          *regexp.Regexp
	replacement string
}{
	// PEM 私钥块
	{
		regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`),
		"[REDACTED_PRIVATE_KEY]",
	},
	// JWT 令牌
	{
		regexp.MustCompile(`eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`),
		"[REDACTED_JWT]",
	},
	// 常见敏感环境变量或键值赋值（兼容 DB_PASSWORD=xxx、API_KEY=xxx、password: xxx 等形式）
	{
		regexp.MustCompile(`(?i)(^|[\s_-])(password|passwd|secret|api_key|apikey|access_token|private_key)\s*[:=]\s*["']?([^\s"']{4,})["']?`),
		"$1$2=[REDACTED]",
	},
}

// MaskSensitiveOutput 对 SSH 命令返回内容执行常见敏感信息脱敏，防止密钥回显进入 LLM 上下文或审计库。
func MaskSensitiveOutput(text string) string {
	if text == "" {
		return ""
	}
	masked := text
	for _, p := range sensitiveOutputPatterns {
		masked = p.re.ReplaceAllString(masked, p.replacement)
	}
	return masked
}

// TruncateOutput 按最大字节数截断输出，并返回是否已截断。
func TruncateOutput(text string, maxBytes int) (string, bool) {
	if maxBytes <= 0 || len(text) <= maxBytes {
		return text, false
	}
	return text[:maxBytes] + "\n... [输出已截断，超出服务端最大限制]", true
}
