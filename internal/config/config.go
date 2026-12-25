package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

var (
	Version   = "dev"
	Commit    = "unknown"
	BuildTime = "unknown"
)

// Config 应用总配置结构，与 configs/config.yaml.sample 保持同步。
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Security SecurityConfig `mapstructure:"security"`
	Database DatabaseConfig `mapstructure:"database"`
	MCP      MCPConfig      `mapstructure:"mcp"`
	SSH      SSHConfig      `mapstructure:"ssh"`
	Log      LogConfig      `mapstructure:"log"`
	AI       AIConfig       `mapstructure:"ai"`
}

type ServerConfig struct {
	Host          string `mapstructure:"host"`
	Port          int    `mapstructure:"port"`
	Mode          string `mapstructure:"mode"`
	PublicBaseURL string `mapstructure:"public_base_url"`
}

type SecurityConfig struct {
	MasterKey      string `mapstructure:"master_key"`
	JWTSecret      string `mapstructure:"jwt_secret"`
	JWTExpireHours int    `mapstructure:"jwt_expire_hours"`
}

type DatabaseConfig struct {
	Host                   string `mapstructure:"host"`
	Port                   int    `mapstructure:"port"`
	Database               string `mapstructure:"database"`
	Username               string `mapstructure:"username"`
	Password               string `mapstructure:"password"`
	SSLMode                string `mapstructure:"sslmode"`
	Timezone               string `mapstructure:"timezone"`
	MaxIdleConns           int    `mapstructure:"max_idle_conns"`
	MaxOpenConns           int    `mapstructure:"max_open_conns"`
	ConnMaxLifetimeMinutes int    `mapstructure:"conn_max_lifetime_minutes"`
}

type MCPConfig struct {
	Enabled             bool     `mapstructure:"enabled"`
	AllowedOrigins      []string `mapstructure:"allowed_origins"`
	MaxBodyBytes        int64    `mapstructure:"max_body_bytes"`
	SSEKeepAliveSeconds int      `mapstructure:"sse_keepalive_seconds"`
}

type SSHConfig struct {
	ConnectTimeoutSeconds    int  `mapstructure:"connect_timeout_seconds"`
	DefaultExecTimeoutSecs   int  `mapstructure:"default_exec_timeout_seconds"`
	MaxExecTimeoutSecs       int  `mapstructure:"max_exec_timeout_seconds"`
	MaxOutputBytes           int  `mapstructure:"max_output_bytes"`
	PoolIdleSeconds          int  `mapstructure:"pool_idle_seconds"`
	StrictHostKeyChecking    bool `mapstructure:"strict_host_key_checking"`
}

type LogConfig struct {
	Level          string `mapstructure:"level"`
	OutputPath     string `mapstructure:"output_path"`
	AuditToDB      bool   `mapstructure:"audit_to_database"`
	AuditToFile    bool   `mapstructure:"audit_to_file"`
}

type AIConfig struct {
	Enabled        bool   `mapstructure:"enabled"`
	Provider       string `mapstructure:"provider"`
	BaseURL        string `mapstructure:"base_url"`
	APIKey         string `mapstructure:"api_key"`
	Model          string `mapstructure:"model"`
	TimeoutSeconds int    `mapstructure:"timeout_seconds"`
}

// AppConfig 全局配置实例，在启动加载完成后只读访问。
var AppConfig *Config

// Load 从 YAML 配置文件与环境变量加载配置。
func Load(configPath string) (*Config, error) {
	v := viper.New()
	setDefaults(v)

	if configPath != "" {
		v.SetConfigFile(configPath)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("读取配置文件 %s 失败: %w", configPath, err)
		}
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath("configs")
		v.AddConfigPath(".")
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("读取默认配置文件失败: %w", err)
		}
	}

	v.SetEnvPrefix("SHELL_MCP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	AppConfig = cfg
	return cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.mode", "release")
	v.SetDefault("security.jwt_expire_hours", 12)

	v.SetDefault("database.host", "127.0.0.1")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.sslmode", "disable")
	v.SetDefault("database.timezone", "Asia/Shanghai")
	v.SetDefault("database.max_idle_conns", 10)
	v.SetDefault("database.max_open_conns", 50)
	v.SetDefault("database.conn_max_lifetime_minutes", 60)

	v.SetDefault("mcp.enabled", true)
	v.SetDefault("mcp.max_body_bytes", 1048576)
	v.SetDefault("mcp.sse_keepalive_seconds", 15)

	v.SetDefault("ssh.connect_timeout_seconds", 10)
	v.SetDefault("ssh.default_exec_timeout_seconds", 30)
	v.SetDefault("ssh.max_exec_timeout_seconds", 300)
	v.SetDefault("ssh.max_output_bytes", 65536)
	v.SetDefault("ssh.pool_idle_seconds", 120)
	v.SetDefault("ssh.strict_host_key_checking", false)

	v.SetDefault("log.level", "info")
	v.SetDefault("log.output_path", "logs/app.log")
	v.SetDefault("log.audit_to_database", true)
	v.SetDefault("log.audit_to_file", false)

	v.SetDefault("ai.enabled", false)
	v.SetDefault("ai.provider", "openai")
	v.SetDefault("ai.timeout_seconds", 30)
}

// Validate 校验关键配置项是否完整合法。
func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("server.port 配置无效: %d", c.Server.Port)
	}
	if c.Security.MasterKey == "" {
		return fmt.Errorf("security.master_key 不能为空")
	}
	if c.Security.JWTSecret == "" {
		return fmt.Errorf("security.jwt_secret 不能为空")
	}
	if c.Security.JWTExpireHours <= 0 {
		c.Security.JWTExpireHours = 12
	}
	if c.Database.Database == "" || c.Database.Username == "" {
		return fmt.Errorf("database.database 与 database.username 不能为空")
	}
	if c.SSH.DefaultExecTimeoutSecs <= 0 {
		c.SSH.DefaultExecTimeoutSecs = 30
	}
	if c.SSH.MaxExecTimeoutSecs < c.SSH.DefaultExecTimeoutSecs {
		c.SSH.MaxExecTimeoutSecs = c.SSH.DefaultExecTimeoutSecs
	}
	if c.SSH.ConnectTimeoutSeconds <= 0 {
		c.SSH.ConnectTimeoutSeconds = 10
	}
	if c.SSH.MaxOutputBytes <= 0 {
		c.SSH.MaxOutputBytes = 65536
	}
	if c.MCP.MaxBodyBytes <= 0 {
		c.MCP.MaxBodyBytes = 1 << 20
	}
	if c.MCP.SSEKeepAliveSeconds <= 0 {
		c.MCP.SSEKeepAliveSeconds = 15
	}
	return nil
}

// DSN 构造 PostgreSQL 连接串。
func (d DatabaseConfig) DSN() string {
	tz := d.Timezone
	if tz == "" {
		tz = "Asia/Shanghai"
	}
	ssl := d.SSLMode
	if ssl == "" {
		ssl = "disable"
	}
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		d.Host, d.Port, d.Username, d.Password, d.Database, ssl, tz,
	)
}

// Addr 返回 HTTP 监听地址。
func (s ServerConfig) Addr() string {
	host := s.Host
	if host == "" {
		host = "0.0.0.0"
	}
	return fmt.Sprintf("%s:%d", host, s.Port)
}

// JWTExpireDuration 返回 JWT 有效期。
func (s SecurityConfig) JWTExpireDuration() time.Duration {
	hours := s.JWTExpireHours
	if hours <= 0 {
		hours = 12
	}
	return time.Duration(hours) * time.Hour
}
