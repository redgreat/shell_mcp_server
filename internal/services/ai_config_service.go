package services

import (
	"errors"
	"strings"

	"github.com/redgreat/shell_mcp_server/internal/config"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/utils"
	"gorm.io/gorm"
)

type AIConfigService struct {
	db *gorm.DB
}

func NewAIConfigService(db *gorm.DB) *AIConfigService {
	return &AIConfigService{db: db}
}

type SaveAIConfigInput struct {
	Name       string `json:"name" binding:"required"`
	Provider   string `json:"provider" binding:"required"`
	BaseURL    string `json:"base_url" binding:"required"`
	APIKey     string `json:"api_key"`
	ModelName  string `json:"model_name" binding:"required"`
	IsActive   bool   `json:"is_active"`
	TimeoutSec int    `json:"timeout_sec"`
}

func (s *AIConfigService) List() ([]models.AIConfigView, error) {
	var items []models.AIConfig
	if err := s.db.Order("id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	views := make([]models.AIConfigView, 0, len(items))
	for _, item := range items {
		views = append(views, item.ToView())
	}
	return views, nil
}

func (s *AIConfigService) Save(id uint, in SaveAIConfigInput) (*models.AIConfigView, error) {
	if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.ModelName) == "" {
		return nil, errors.New("配置名称与模型名称不能为空")
	}
	timeout := in.TimeoutSec
	if timeout <= 0 {
		timeout = 30
	}

	var cfg models.AIConfig
	if id > 0 {
		if err := s.db.First(&cfg, id).Error; err != nil {
			return nil, errors.New("AI 配置不存在")
		}
	} else {
		if in.APIKey == "" {
			return nil, errors.New("新建 AI 配置必须提供 API Key")
		}
	}

	cfg.Name = strings.TrimSpace(in.Name)
	cfg.Provider = strings.TrimSpace(in.Provider)
	cfg.BaseURL = strings.TrimSpace(in.BaseURL)
	cfg.ModelName = strings.TrimSpace(in.ModelName)
	cfg.IsActive = in.IsActive
	cfg.TimeoutSec = timeout
	if in.APIKey != "" {
		enc, err := utils.EncryptSecret(in.APIKey, config.AppConfig.Security.MasterKey)
		if err != nil {
			return nil, err
		}
		cfg.APIKeyEnc = enc
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if cfg.IsActive {
			if err := tx.Model(&models.AIConfig{}).Where("id <> ?", cfg.ID).Update("is_active", false).Error; err != nil {
				return err
			}
		}
		return tx.Save(&cfg).Error
	})
	if err != nil {
		return nil, err
	}
	view := cfg.ToView()
	return &view, nil
}

func (s *AIConfigService) Delete(id uint) error {
	return s.db.Delete(&models.AIConfig{}, id).Error
}
