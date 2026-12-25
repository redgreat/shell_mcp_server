package config

import "testing"

func TestDatabaseDSNAndDefaults(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Host: "127.0.0.1", Port: 8080},
		Security: SecurityConfig{
			MasterKey:      "test-master-key",
			JWTSecret:      "test-jwt-secret",
			JWTExpireHours: 6,
		},
		Database: DatabaseConfig{
			Host:     "127.0.0.1",
			Port:     5432,
			Database: "shell_mcp",
			Username: "shell_mcp",
			Password: "secret",
		},
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got err: %v", err)
	}
	if cfg.Server.Addr() != "127.0.0.1:8080" {
		t.Fatalf("unexpected addr: %s", cfg.Server.Addr())
	}
	if cfg.SSH.DefaultExecTimeoutSecs != 30 || cfg.SSH.MaxExecTimeoutSecs != 30 {
		t.Fatalf("expected default ssh timeout 30, got %d/%d", cfg.SSH.DefaultExecTimeoutSecs, cfg.SSH.MaxExecTimeoutSecs)
	}
	if dsn := cfg.Database.DSN(); dsn == "" {
		t.Fatalf("expected non-empty dsn")
	}
}
