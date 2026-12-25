package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/redgreat/shell_mcp_server/internal/app"
	"github.com/redgreat/shell_mcp_server/internal/config"
)

func main() {
	applyMemoryLimit()

	configPath := strings.TrimSpace(os.Getenv("CONFIG_PATH"))
	if configPath == "" {
		configPath = "configs/config.yaml"
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("加载配置失败（请先复制 configs/config.yaml.sample 为 configs/config.yaml）: %v", err)
	}

	app.SetupLogging(cfg.Log.OutputPath)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, cfg); err != nil {
		log.Fatalf("服务运行失败: %v", err)
	}
}

func applyMemoryLimit() {
	if os.Getenv("GOMEMLIMIT") != "" {
		return
	}
	// Linux cgroup v2 内存感知，与 mergewong 保持一致
	raw, err := os.ReadFile("/sys/fs/cgroup/memory.max")
	if err != nil {
		return
	}
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "max" {
		return
	}
	var limitBytes int64
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return
		}
		limitBytes = limitBytes*10 + int64(ch-'0')
	}
	if limitBytes > 64*1024*1024 {
		debug.SetMemoryLimit(int64(float64(limitBytes) * 0.9))
	}
}
