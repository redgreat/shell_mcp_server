package services

import (
	"log"
	"time"

	"github.com/redgreat/shell_mcp_server/internal/models"
	"gorm.io/gorm"
)

// AuditService 负责 MCP/Shell 运行态审计日志与后台系统操作日志的写入与查询。
type AuditService struct {
	db *gorm.DB
}

func NewAuditService(db *gorm.DB) *AuditService {
	return &AuditService{db: db}
}

// RecordAuditLog 记录一次 MCP/SSH 执行审计日志（失败仅记标准日志，绝不阻断主业务）。
func (s *AuditService) RecordAuditLog(entry models.AuditLog) {
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now()
	}
	if entry.Metadata == nil {
		entry.Metadata = models.JSONMap{}
	}
	if err := s.db.Create(&entry).Error; err != nil {
		log.Printf("[AuditLog] 写入执行审计日志失败: %v", err)
	}
}

// RecordSystemLog 记录一次后台管理操作审计日志（禁止传入密码或明文密钥）。
func (s *AuditService) RecordSystemLog(entry models.SystemLog) {
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now()
	}
	if entry.Details == nil {
		entry.Details = models.JSONMap{}
	}
	if err := s.db.Create(&entry).Error; err != nil {
		log.Printf("[SystemLog] 写入系统操作日志失败: %v", err)
	}
}

type AuditLogFilter struct {
	Page        int
	PageSize    int
	AccessKeyID uint
	HostID      uint
	ToolName    string
	Status      string
	Keyword     string
}

func (s *AuditService) ListAuditLogs(f AuditLogFilter) ([]models.AuditLog, int64, error) {
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 || f.PageSize > 200 {
		f.PageSize = 20
	}

	q := s.db.Model(&models.AuditLog{})
	if f.AccessKeyID > 0 {
		q = q.Where("access_key_id = ?", f.AccessKeyID)
	}
	if f.HostID > 0 {
		q = q.Where("host_id = ?", f.HostID)
	}
	if f.ToolName != "" {
		q = q.Where("tool_name = ?", f.ToolName)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Keyword != "" {
		like := "%" + f.Keyword + "%"
		q = q.Where("command ILIKE ? OR host_name ILIKE ? OR key_prefix ILIKE ? OR error_message ILIKE ?", like, like, like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []models.AuditLog
	err := q.Order("created_at DESC").
		Offset((f.Page - 1) * f.PageSize).
		Limit(f.PageSize).
		Find(&items).Error
	return items, total, err
}

type SystemLogFilter struct {
	Page         int
	PageSize     int
	Operation    string
	ResourceType string
	Keyword      string
}

func (s *AuditService) ListSystemLogs(f SystemLogFilter) ([]models.SystemLog, int64, error) {
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 || f.PageSize > 200 {
		f.PageSize = 20
	}

	q := s.db.Model(&models.SystemLog{})
	if f.Operation != "" {
		q = q.Where("operation = ?", f.Operation)
	}
	if f.ResourceType != "" {
		q = q.Where("resource_type = ?", f.ResourceType)
	}
	if f.Keyword != "" {
		like := "%" + f.Keyword + "%"
		q = q.Where("username ILIKE ? OR operation ILIKE ? OR resource_type ILIKE ?", like, like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []models.SystemLog
	err := q.Order("created_at DESC").
		Offset((f.Page - 1) * f.PageSize).
		Limit(f.PageSize).
		Find(&items).Error
	return items, total, err
}

// DashboardStats 总览仪表盘统计数据。
type DashboardStats struct {
	HostTotal          int64            `json:"host_total"`
	HostActive         int64            `json:"host_active"`
	AccessKeyTotal     int64            `json:"access_key_total"`
	AccessKeyActive    int64            `json:"access_key_active"`
	UserTotal          int64            `json:"user_total"`
	Exec24hTotal       int64            `json:"exec_24h_total"`
	Exec24hFailed      int64            `json:"exec_24h_failed"`
	Exec24hBlocked     int64            `json:"exec_24h_blocked"`
	RecentAuditLogs    []models.AuditLog `json:"recent_audit_logs"`
}

func (s *AuditService) GetDashboardStats() (*DashboardStats, error) {
	stats := &DashboardStats{
		RecentAuditLogs: []models.AuditLog{},
	}
	s.db.Model(&models.SSHHost{}).Count(&stats.HostTotal)
	s.db.Model(&models.SSHHost{}).Where("status = 1").Count(&stats.HostActive)
	s.db.Model(&models.AccessKey{}).Count(&stats.AccessKeyTotal)
	s.db.Model(&models.AccessKey{}).Where("status = 1").Count(&stats.AccessKeyActive)
	s.db.Model(&models.User{}).Count(&stats.UserTotal)

	since := time.Now().Add(-24 * time.Hour)
	s.db.Model(&models.AuditLog{}).Where("created_at >= ?", since).Count(&stats.Exec24hTotal)
	s.db.Model(&models.AuditLog{}).Where("created_at >= ? AND status = ?", since, "failed").Count(&stats.Exec24hFailed)
	s.db.Model(&models.AuditLog{}).Where("created_at >= ? AND status = ?", since, "blocked").Count(&stats.Exec24hBlocked)

	s.db.Order("created_at DESC").Limit(8).Find(&stats.RecentAuditLogs)
	return stats, nil
}
