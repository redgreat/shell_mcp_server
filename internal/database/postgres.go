package database

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/redgreat/shell_mcp_server/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	defaultDB *gorm.DB
	once      sync.Once
	initErr   error
)

// Init 初始化全局 PostgreSQL 管理数据库连接。
func Init(cfg config.DatabaseConfig) (*gorm.DB, error) {
	once.Do(func() {
		gormCfg := &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
			NowFunc: func() time.Time {
				return time.Now().Local()
			},
		}

		db, err := gorm.Open(postgres.Open(cfg.DSN()), gormCfg)
		if err != nil {
			initErr = fmt.Errorf("连接 PostgreSQL 失败: %w", err)
			return
		}

		sqlDB, err := db.DB()
		if err != nil {
			initErr = fmt.Errorf("获取底层 sql.DB 失败: %w", err)
			return
		}

		if cfg.MaxIdleConns > 0 {
			sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
		}
		if cfg.MaxOpenConns > 0 {
			sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
		}
		lifetime := time.Duration(cfg.ConnMaxLifetimeMinutes) * time.Minute
		if lifetime <= 0 {
			lifetime = time.Hour
		}
		sqlDB.SetConnMaxLifetime(lifetime)

		if err := sqlDB.Ping(); err != nil {
			initErr = fmt.Errorf("PostgreSQL Ping 失败: %w", err)
			return
		}

		defaultDB = db
		log.Printf("PostgreSQL 连接成功: host=%s port=%d db=%s", cfg.Host, cfg.Port, cfg.Database)
	})
	return defaultDB, initErr
}

// GetDB 获取已初始化的管理库连接。
func GetDB() (*gorm.DB, error) {
	if defaultDB == nil {
		return nil, fmt.Errorf("数据库尚未初始化")
	}
	return defaultDB, nil
}

// Close 关闭底层数据库连接池。
func Close() error {
	if defaultDB == nil {
		return nil
	}
	sqlDB, err := defaultDB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
