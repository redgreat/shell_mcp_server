package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"

	"github.com/redgreat/shell_mcp_server/internal/app"
	"github.com/redgreat/shell_mcp_server/internal/config"
)

// defaultPGMirror 默认使用国内 Maven 镜像下载 PostgreSQL 二进制，避免官方源在网络不佳时中断。
const defaultPGMirror = "https://maven.aliyun.com/repository/public"

// 本地开发入口：自动启动嵌入式 PostgreSQL（真实 PG 二进制子进程，非 Docker 镜像），
// 无需安装数据库或任何外部依赖即可完整跑通管理台与 MCP 接口。
// 用法：go run ./cmd/devserver
// 可选环境变量：
//
//	DEV_HTTP_PORT  管理台端口（默认 8080）
//	DEV_PG_PORT    嵌入式数据库端口（默认 55432）
//	DEV_PG_MIRROR  PostgreSQL 二进制下载源（默认阿里云 Maven 镜像）
func main() {
	if err := run(); err != nil {
		log.Fatalf("本地开发服务退出: %v", err)
	}
}

func run() error {
	httpPort := envInt("DEV_HTTP_PORT", 8080)
	pgPort := envInt("DEV_PG_PORT", 55432)

	baseDir := filepath.Join("data", "dev-pg")
	pgConfig := embeddedpostgres.DefaultConfig().
		Username("postgres").
		Password("postgres").
		Database("shell_mcp_server").
		Port(uint32(pgPort)).
		Version(embeddedpostgres.V16).
		BinaryRepositoryURL(envString("DEV_PG_MIRROR", defaultPGMirror)).
		RuntimePath(filepath.Join(baseDir, "runtime")).
		DataPath(filepath.Join(baseDir, "data")).
		CachePath(filepath.Join(baseDir, "cache"))

	pg := embeddedpostgres.NewDatabase(pgConfig)
	log.Println("正在启动本地嵌入式 PostgreSQL（首次运行会下载 PostgreSQL 二进制，之后复用本地缓存）...")
	if err := pg.Start(); err != nil {
		return fmt.Errorf("启动嵌入式 PostgreSQL 失败: %w", err)
	}
	// 使用 defer 而非 log.Fatalf，确保端口占用等异常退出时数据库进程也能被回收
	defer func() {
		log.Println("正在停止嵌入式 PostgreSQL...")
		if err := pg.Stop(); err != nil {
			log.Printf("停止嵌入式 PostgreSQL 失败: %v", err)
		}
	}()

	cfg := devConfig(httpPort, pgPort)
	config.AppConfig = cfg
	app.SetupLogging(cfg.Log.OutputPath)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fmt.Printf("本地开发模式已启动\n  管理台:   http://127.0.0.1:%d\n  默认账号: admin / admin123\n  数据库:   嵌入式 PostgreSQL 127.0.0.1:%d（数据目录 %s）\n\n", httpPort, pgPort, baseDir)

	return app.Run(ctx, cfg)
}

// devConfig 构造仅用于本地开发的配置，绝不用于生产环境。
func devConfig(httpPort, pgPort int) *config.Config {
	return &config.Config{
		Server: config.ServerConfig{
			Host: "127.0.0.1",
			Port: httpPort,
			Mode: "debug",
		},
		Security: config.SecurityConfig{
			MasterKey:      "dev-only-master-key-change-me-please-32b",
			JWTSecret:      "dev-only-jwt-secret-change-me-please-32b",
			JWTExpireHours: 12,
		},
		Database: config.DatabaseConfig{
			Host:                   "127.0.0.1",
			Port:                   pgPort,
			Database:               "shell_mcp_server",
			Username:               "postgres",
			Password:               "postgres",
			SSLMode:                "disable",
			Timezone:               "Asia/Shanghai",
			MaxIdleConns:           5,
			MaxOpenConns:           20,
			ConnMaxLifetimeMinutes: 60,
		},
		MCP: config.MCPConfig{
			Enabled:             true,
			MaxBodyBytes:        1 << 20,
			SSEKeepAliveSeconds: 15,
		},
		SSH: config.SSHConfig{
			ConnectTimeoutSeconds:  10,
			DefaultExecTimeoutSecs: 30,
			MaxExecTimeoutSecs:     300,
			MaxOutputBytes:         65536,
			PoolIdleSeconds:        120,
		},
		Log: config.LogConfig{
			Level:      "debug",
			OutputPath: filepath.Join("logs", "dev.log"),
			AuditToDB:  true,
		},
		AI: config.AIConfig{
			Enabled:        false,
			Provider:       "openai",
			TimeoutSeconds: 30,
		},
	}
}

func envInt(key string, fallback int) int {
	if raw := strings.TrimSpace(os.Getenv(key)); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			return n
		}
	}
	return fallback
}

func envString(key, fallback string) string {
	if raw := strings.TrimSpace(os.Getenv(key)); raw != "" {
		return raw
	}
	return fallback
}
