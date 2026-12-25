package models

import "time"

// GlobalSecurityRule 全局 Shell 命令安全策略规则。
type GlobalSecurityRule struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	Name        string    `gorm:"size:128;not null" json:"name"`
	RuleType    string    `gorm:"size:16;not null;default:'deny'" json:"rule_type"` // allow | deny
	Pattern     string    `gorm:"size:255;not null" json:"pattern"`
	MatchMode   string    `gorm:"size:16;not null;default:'prefix'" json:"match_mode"` // prefix | regex
	RiskLevel   string    `gorm:"size:16;not null;default:'high'" json:"risk_level"`   // low | medium | high | critical
	Action      string    `gorm:"size:16;not null;default:'block'" json:"action"`      // warn | block
	Description string    `gorm:"size:255;not null;default:''" json:"description"`
	Status      int16     `gorm:"not null;default:1" json:"status"` // 1=启用, 0=禁用
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (GlobalSecurityRule) TableName() string { return "global_security_rules" }

// AIConfig 可选内置 AI / LLM 服务配置。
type AIConfig struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	Name       string    `gorm:"size:64;uniqueIndex:uk_ai_configs_name;not null" json:"name"`
	Provider   string    `gorm:"size:32;not null;default:'openai'" json:"provider"`
	BaseURL    string    `gorm:"size:255;not null;default:''" json:"base_url"`
	APIKeyEnc  string    `gorm:"type:text;not null;default:''" json:"-"`
	ModelName  string    `gorm:"size:128;not null;default:''" json:"model_name"`
	IsActive   bool      `gorm:"not null;default:false" json:"is_active"`
	TimeoutSec int       `gorm:"not null;default:30" json:"timeout_sec"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (AIConfig) TableName() string { return "ai_configs" }

// AIConfigView 脱敏后的 AI 配置视图。
type AIConfigView struct {
	AIConfig
	HasAPIKey bool `json:"has_api_key"`
}

func (c AIConfig) ToView() AIConfigView {
	return AIConfigView{
		AIConfig:  c,
		HasAPIKey: c.APIKeyEnc != "",
	}
}
