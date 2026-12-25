package services

import (
	"errors"
	"strings"
	"time"

	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/utils"
	"gorm.io/gorm"
)

type AccessKeyService struct {
	db *gorm.DB
}

func NewAccessKeyService(db *gorm.DB) *AccessKeyService {
	return &AccessKeyService{db: db}
}

type CreateAccessKeyInput struct {
	Name             string     `json:"name" binding:"required"`
	UserID           *uint      `json:"user_id"`
	Description      string     `json:"description"`
	RiskCheckEnabled *bool      `json:"risk_check_enabled"`
	ExpiresAt        *time.Time `json:"expires_at"`
	CollaboratorIDs  []uint     `json:"collaborator_ids"`
}

type CreatedAccessKeyResult struct {
	AccessKey models.AccessKeyView `json:"access_key"`
	PlainKey  string               `json:"plain_key"` // 仅在创建或轮换时返回一次
}

func (s *AccessKeyService) List(actorID uint, roleCode string, page, pageSize int, keyword string) ([]models.AccessKeyView, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	q := s.db.Model(&models.AccessKey{})
	// 普通用户仅可查看自己归属或被分配协作的密钥
	if roleCode != "admin" && roleCode != "operator" && roleCode != "auditor" {
		sub := s.db.Model(&models.AccessKeyUser{}).Select("access_key_id").Where("user_id = ?", actorID)
		q = q.Where("user_id = ? OR created_by = ? OR id IN (?)", actorID, actorID, sub)
	}
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("name ILIKE ? OR key_prefix ILIKE ? OR description ILIKE ?", like, like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var keys []models.AccessKey
	if err := q.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&keys).Error; err != nil {
		return nil, 0, err
	}

	userNames := map[uint]string{}
	var users []models.User
	s.db.Unscoped().Find(&users)
	for _, u := range users {
		userNames[u.ID] = u.Username
	}

	views := make([]models.AccessKeyView, 0, len(keys))
	for _, k := range keys {
		var hostCnt, ipCnt int64
		s.db.Model(&models.HostPermission{}).Where("access_key_id = ?", k.ID).Count(&hostCnt)
		s.db.Model(&models.IPWhitelist{}).Where("access_key_id = ?", k.ID).Count(&ipCnt)

		owner := ""
		if k.UserID != nil {
			owner = userNames[*k.UserID]
		}
		views = append(views, models.AccessKeyView{
			AccessKey:     k,
			OwnerUsername: owner,
			HostCount:     hostCnt,
			IPRuleCount:   ipCnt,
		})
	}
	return views, total, nil
}

func (s *AccessKeyService) Create(actorID uint, in CreateAccessKeyInput) (*CreatedAccessKeyResult, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, errors.New("访问密钥名称不能为空")
	}

	plain, prefix, hash, err := utils.GenerateAccessKey()
	if err != nil {
		return nil, err
	}

	riskCheck := true
	if in.RiskCheckEnabled != nil {
		riskCheck = *in.RiskCheckEnabled
	}

	key := models.AccessKey{
		Name:             name,
		KeyPrefix:        prefix,
		KeyHash:          hash,
		UserID:           in.UserID,
		Description:      strings.TrimSpace(in.Description),
		Status:           1,
		RiskCheckEnabled: riskCheck,
		ExpiresAt:        in.ExpiresAt,
		CreatedBy:        &actorID,
	}
	if err := s.db.Create(&key).Error; err != nil {
		return nil, err
	}
	if len(in.CollaboratorIDs) > 0 {
		_ = s.SetCollaborators(key.ID, in.CollaboratorIDs)
	}

	return &CreatedAccessKeyResult{
		AccessKey: models.AccessKeyView{AccessKey: key},
		PlainKey:  plain,
	}, nil
}

type UpdateAccessKeyInput struct {
	Name             *string    `json:"name"`
	UserID           *uint      `json:"user_id"`
	Description      *string    `json:"description"`
	Status           *int16     `json:"status"`
	RiskCheckEnabled *bool      `json:"risk_check_enabled"`
	ExpiresAt        *time.Time `json:"expires_at"`
}

func (s *AccessKeyService) Update(id uint, in UpdateAccessKeyInput) (*models.AccessKey, error) {
	var key models.AccessKey
	if err := s.db.First(&key, id).Error; err != nil {
		return nil, errors.New("访问密钥不存在")
	}
	updates := map[string]interface{}{}
	if in.Name != nil && strings.TrimSpace(*in.Name) != "" {
		updates["name"] = strings.TrimSpace(*in.Name)
	}
	if in.UserID != nil {
		updates["user_id"] = *in.UserID
	}
	if in.Description != nil {
		updates["description"] = strings.TrimSpace(*in.Description)
	}
	if in.Status != nil {
		if *in.Status == 1 {
			updates["status"] = int16(1)
		} else {
			updates["status"] = int16(0)
		}
	}
	if in.RiskCheckEnabled != nil {
		updates["risk_check_enabled"] = *in.RiskCheckEnabled
	}
	if in.ExpiresAt != nil {
		updates["expires_at"] = *in.ExpiresAt
	}
	if len(updates) > 0 {
		if err := s.db.Model(&key).Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	_ = s.db.First(&key, id).Error
	return &key, nil
}

// Rotate 轮换指定访问密钥的密钥串（仅返回新明文一次）。
func (s *AccessKeyService) Rotate(id uint) (*CreatedAccessKeyResult, error) {
	var key models.AccessKey
	if err := s.db.First(&key, id).Error; err != nil {
		return nil, errors.New("访问密钥不存在")
	}
	plain, prefix, hash, err := utils.GenerateAccessKey()
	if err != nil {
		return nil, err
	}
	if err := s.db.Model(&key).Updates(map[string]interface{}{
		"key_prefix": prefix,
		"key_hash":   hash,
	}).Error; err != nil {
		return nil, err
	}
	_ = s.db.First(&key, id).Error
	return &CreatedAccessKeyResult{
		AccessKey: models.AccessKeyView{AccessKey: key},
		PlainKey:  plain,
	}, nil
}

func (s *AccessKeyService) Delete(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("access_key_id = ?", id).Delete(&models.HostPermission{}).Error; err != nil {
			return err
		}
		if err := tx.Where("access_key_id = ?", id).Delete(&models.IPWhitelist{}).Error; err != nil {
			return err
		}
		if err := tx.Where("access_key_id = ?", id).Delete(&models.AccessKeyUser{}).Error; err != nil {
			return err
		}
		var key models.AccessKey
		if err := tx.First(&key, id).Error; err != nil {
			return errors.New("访问密钥不存在")
		}
		return tx.Delete(&key).Error
	})
}

func (s *AccessKeyService) SetCollaborators(keyID uint, userIDs []uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("access_key_id = ?", keyID).Delete(&models.AccessKeyUser{}).Error; err != nil {
			return err
		}
		seen := map[uint]struct{}{}
		for _, uid := range userIDs {
			if _, ok := seen[uid]; ok {
				continue
			}
			seen[uid] = struct{}{}
			if err := tx.Create(&models.AccessKeyUser{AccessKeyID: keyID, UserID: uid}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ListIPWhitelists 列出指定访问密钥的 IP/CIDR 白名单规则。
func (s *AccessKeyService) ListIPWhitelists(keyID uint) ([]models.IPWhitelist, error) {
	var items []models.IPWhitelist
	err := s.db.Where("access_key_id = ?", keyID).Order("id ASC").Find(&items).Error
	return items, err
}

func (s *AccessKeyService) AddIPWhitelist(keyID uint, cidr, description string) (*models.IPWhitelist, error) {
	cidr = strings.TrimSpace(cidr)
	if cidr == "" {
		return nil, errors.New("IP 或 CIDR 规则不能为空")
	}
	item := models.IPWhitelist{
		AccessKeyID: keyID,
		CIDR:        cidr,
		Description: strings.TrimSpace(description),
	}
	if err := s.db.Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *AccessKeyService) DeleteIPWhitelist(keyID, ruleID uint) error {
	return s.db.Where("id = ? AND access_key_id = ?", ruleID, keyID).Delete(&models.IPWhitelist{}).Error
}

// Authenticate 校验 MCP 请求传入的明文访问密钥，并返回密钥记录与 IP 白名单规则。
func (s *AccessKeyService) Authenticate(plainKey string) (*models.AccessKey, []string, error) {
	plainKey = strings.TrimSpace(plainKey)
	if plainKey == "" {
		return nil, nil, errors.New("缺少访问密钥")
	}
	hash := utils.HashAccessKey(plainKey)
	var key models.AccessKey
	if err := s.db.Where("key_hash = ?", hash).First(&key).Error; err != nil {
		return nil, nil, errors.New("访问密钥无效")
	}
	if key.Status != 1 {
		return nil, nil, errors.New("访问密钥已被禁用")
	}
	if key.ExpiresAt != nil && time.Now().After(*key.ExpiresAt) {
		return nil, nil, errors.New("访问密钥已过期")
	}

	var rules []string
	s.db.Model(&models.IPWhitelist{}).Where("access_key_id = ?", key.ID).Pluck("cidr", &rules)

	now := time.Now()
	s.db.Model(&key).Update("last_used_at", now)
	key.LastUsedAt = &now

	return &key, rules, nil
}
