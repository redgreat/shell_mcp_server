package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/redgreat/shell_mcp_server/internal/config"
	"github.com/redgreat/shell_mcp_server/internal/database"
	"github.com/redgreat/shell_mcp_server/internal/migrations"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/utils"
	"gorm.io/gorm"
)

// admin-tool 运维命令行小工具，支持在管理机终端重置管理员密码或初始化数据库。
// 用法：
//   go run ./cmd/admin-tool init-db
//   go run ./cmd/admin-tool reset-password admin <新密码>
func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: admin-tool <init-db | reset-password <username> <new-password>>")
		os.Exit(2)
	}

	cfgPath := strings.TrimSpace(os.Getenv("CONFIG_PATH"))
	if cfgPath == "" {
		cfgPath = "configs/config.yaml"
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	db, err := database.Init(cfg.Database)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer database.Close()

	switch os.Args[1] {
	case "init-db":
		if err := migrations.Run(db); err != nil {
			log.Fatalf("初始化失败: %v", err)
		}
		fmt.Println("数据库表结构与基础角色数据初始化完成。")
	case "reset-password":
		if len(os.Args) >= 4 {
			resetPassword(db, os.Args[2], os.Args[3])
			return
		}
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("用户名 [admin]: ")
		username, _ := reader.ReadString('\n')
		username = strings.TrimSpace(username)
		if username == "" {
			username = "admin"
		}
		fmt.Print("新密码: ")
		var pwd string
		fmt.Scanln(&pwd)
		resetPassword(db, username, strings.TrimSpace(pwd))
	default:
		fmt.Printf("未知子命令: %s\n", os.Args[1])
		os.Exit(2)
	}
}

func resetPassword(db *gorm.DB, username, newPassword string) {
	if len(newPassword) < 6 {
		log.Fatalf("新密码长度不能少于 6 位")
	}
	var user models.User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		log.Fatalf("用户 %s 不存在: %v", username, err)
	}
	hash, err := utils.HashPassword(newPassword)
	if err != nil {
		log.Fatalf("密码加密失败: %v", err)
	}
	db.Model(&models.UserSession{}).Where("user_id = ?", user.ID).Update("revoked", true)
	if err := db.Model(&user).Updates(map[string]interface{}{
		"password_hash": hash,
		"token_version": gorm.Expr("token_version + 1"),
	}).Error; err != nil {
		log.Fatalf("更新密码失败: %v", err)
	}
	fmt.Printf("用户 %s 的密码已成功重置，旧会话已全部失效。\n", username)
}
