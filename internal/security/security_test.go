package security

import (
	"net/http"
	"testing"

	"github.com/redgreat/shell_mcp_server/internal/models"
)

func TestCheckIPAllowed(t *testing.T) {
	ok, err := CheckIPAllowed("10.1.2.3", nil)
	if err != nil || !ok {
		t.Fatalf("empty rules should allow all, got ok=%v err=%v", ok, err)
	}

	ok, _ = CheckIPAllowed("10.1.2.3", []string{"10.1.0.0/16", "192.168.1.5"})
	if !ok {
		t.Fatalf("expected 10.1.2.3 to match 10.1.0.0/16")
	}

	ok, _ = CheckIPAllowed("172.16.0.1", []string{"10.1.0.0/16", "192.168.1.5"})
	if ok {
		t.Fatalf("expected 172.16.0.1 to be blocked")
	}
}

func TestExtractClientIP(t *testing.T) {
	req, _ := http.NewRequest("GET", "/mcp", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.1")
	if got := ExtractClientIP(req); got != "203.0.113.9" {
		t.Fatalf("expected 203.0.113.9, got %s", got)
	}
}

func TestAssessCommand(t *testing.T) {
	roPerm := &models.HostPermission{
		PermissionLevel: models.PermLevelReadOnly,
		AllowExec:       false,
	}

	res := AssessCommand("uname -a", roPerm, nil, true)
	if !res.Allowed || res.Category != "read_only" {
		t.Fatalf("expected uname -a allowed as read_only, got %+v", res)
	}

	res = AssessCommand("rm -rf /var/tmp/test", roPerm, nil, true)
	if res.Allowed {
		t.Fatalf("expected rm command blocked in read_only mode")
	}

	fullPerm := &models.HostPermission{
		PermissionLevel: models.PermLevelFullExec,
		AllowExec:       true,
		AllowDangerous:  false,
	}
	res = AssessCommand("rm -rf /", fullPerm, nil, true)
	if res.Allowed || res.RiskLevel != "critical" {
		t.Fatalf("expected rm -rf / blocked even in full_exec without allow_dangerous, got %+v", res)
	}

	restricted := &models.HostPermission{
		PermissionLevel:  models.PermLevelRestrictedExec,
		AllowExec:        true,
		CommandAllowlist: models.StringList{"systemctl status", "docker ps"},
	}
	if r := AssessCommand("systemctl status nginx", restricted, nil, true); !r.Allowed {
		t.Fatalf("expected allowlisted command allowed, got %+v", r)
	}
	if r := AssessCommand("curl http://evil.example", restricted, nil, true); r.Allowed {
		t.Fatalf("expected non-allowlisted command blocked, got %+v", r)
	}
}

func TestValidateRemotePathAndMask(t *testing.T) {
	cleaned, err := ValidateRemotePath("/var/log/nginx/../syslog", []string{"/var/log"})
	if err != nil || cleaned != "/var/log/syslog" {
		t.Fatalf("expected cleaned /var/log/syslog, got %q err=%v", cleaned, err)
	}
	if _, err := ValidateRemotePath("/etc/shadow", []string{"/var/log"}); err == nil {
		t.Fatalf("expected /etc/shadow blocked")
	}

	masked := MaskSensitiveOutput("export DB_PASSWORD=SuperSecret123\nok")
	if masked == "export DB_PASSWORD=SuperSecret123\nok" {
		t.Fatalf("expected sensitive env password to be masked, got %q", masked)
	}
}
