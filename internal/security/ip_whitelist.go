package security

import (
	"fmt"
	"net"
	"net/http"
	"strings"
)

// ExtractClientIP 从 HTTP 请求提取客户端真实 IP（兼容反向代理场景）。
func ExtractClientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return normalizeIP(ip)
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return normalizeIP(xri)
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil {
		return normalizeIP(host)
	}
	return normalizeIP(r.RemoteAddr)
}

func normalizeIP(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "::1" {
		return "127.0.0.1"
	}
	if ip := net.ParseIP(raw); ip != nil {
		if v4 := ip.To4(); v4 != nil {
			return v4.String()
		}
		return ip.String()
	}
	return raw
}

// CheckIPAllowed 校验客户端 IP 是否命中白名单规则列表。
// 约定：未配置任何规则时默认放行；配置至少一条规则后仅允许命中项。
func CheckIPAllowed(clientIP string, rules []string) (bool, error) {
	if len(rules) == 0 {
		return true, nil
	}
	ip := net.ParseIP(normalizeIP(clientIP))
	if ip == nil {
		return false, fmt.Errorf("无法解析客户端 IP: %s", clientIP)
	}

	for _, rawRule := range rules {
		rule := strings.TrimSpace(rawRule)
		if rule == "" {
			continue
		}
		// 支持直接填写单个 IP
		if single := net.ParseIP(rule); single != nil {
			if single.Equal(ip) {
				return true, nil
			}
			continue
		}
		// 支持标准 CIDR（例如 192.168.1.0/24、10.0.0.1/32）
		if !strings.Contains(rule, "/") {
			if ip.To4() != nil {
				rule += "/32"
			} else {
				rule += "/128"
			}
		}
		_, cidr, err := net.ParseCIDR(rule)
		if err != nil {
			continue
		}
		if cidr.Contains(ip) {
			return true, nil
		}
	}
	return false, nil
}
