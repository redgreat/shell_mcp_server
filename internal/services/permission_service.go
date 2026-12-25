package services

import (
	"errors"
	"strings"

	"github.com/redgreat/shell_mcp_server/internal/config"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"gorm.io/gorm"
)

type PermissionService struct {
	db *gorm.DB
}

func NewPermissionService(db *gorm.DB) *PermissionService {
	return &PermissionService{db: db}
}

// HostPermissionView 附带主机名与密钥名的主机授权视图。
type HostPermissionView struct {
	models.HostPermission
	AccessKeyName string `json:"access_key_name"`
	KeyPrefix     string `json:"key_prefix"`
	HostName      string `json:"host_name"`
	HostAddr      string `json:"host_addr"`
}

type UpsertHostPermissionInput struct {
	AccessKeyID      uint              `json:"access_key_id" binding:"required"`
	HostID           uint              `json:"host_id" binding:"required"`
	PermissionLevel  string            `json:"permission_level" binding:"required"`
	AllowExec        bool              `json:"allow_exec"`
	AllowSFTPRead    bool              `json:"allow_sftp_read"`
	AllowSFTPWrite   bool              `json:"allow_sftp_write"`
	AllowDangerous   bool              `json:"allow_dangerous"`
	CommandAllowlist models.StringList `json:"command_allowlist"`
	CommandDenylist  models.StringList `json:"command_denylist"`
	AllowedPaths     models.StringList `json:"allowed_paths"`
	MaxTimeoutSec    int               `json:"max_timeout_sec"`
}

func (s *PermissionService) ListHostPermissions(accessKeyID, hostID uint) ([]HostPermissionView, error) {
	q := s.db.Model(&models.HostPermission{})
	if accessKeyID > 0 {
		q = q.Where("access_key_id = ?", accessKeyID)
	}
	if hostID > 0 {
		q = q.Where("host_id = ?", hostID)
	}
	var items []models.HostPermission
	if err := q.Order("id DESC").Find(&items).Error; err != nil {
		return nil, err
	}

	keyMap := map[uint]models.AccessKey{}
	var keys []models.AccessKey
	s.db.Unscoped().Find(&keys)
	for _, k := range keys {
		keyMap[k.ID] = k
	}
	hostMap := map[uint]models.SSHHost{}
	var hosts []models.SSHHost
	s.db.Unscoped().Find(&hosts)
	for _, h := range hosts {
		hostMap[h.ID] = h
	}

	views := make([]HostPermissionView, 0, len(items))
	for _, item := range items {
		v := HostPermissionView{HostPermission: item}
		if k, ok := keyMap[item.AccessKeyID]; ok {
			v.AccessKeyName = k.Name
			v.KeyPrefix = k.KeyPrefix
		}
		if h, ok := hostMap[item.HostID]; ok {
			v.HostName = h.Name
			v.HostAddr = h.Host
		}
		views = append(views, v)
	}
	return views, nil
}

func (s *PermissionService) UpsertHostPermission(actorID uint, in UpsertHostPermissionInput) (*models.HostPermission, error) {
	level := strings.TrimSpace(in.PermissionLevel)
	if level != models.PermLevelReadOnly && level != models.PermLevelRestrictedExec && level != models.PermLevelFullExec {
		return nil, errors.New("无效的权限档位，仅支持 read_only / restricted_exec / full_exec")
	}
	if level == models.PermLevelReadOnly {
		in.AllowExec = false
		in.AllowSFTPWrite = false
		in.AllowDangerous = false
	}
	maxTimeout := in.MaxTimeoutSec
	if maxTimeout <= 0 {
		maxTimeout = config.AppConfig.SSH.DefaultExecTimeoutSecs
	}
	if maxTimeout > config.AppConfig.SSH.MaxExecTimeoutSecs {
		maxTimeout = config.AppConfig.SSH.MaxExecTimeoutSecs
	}

	var perm models.HostPermission
	err := s.db.Where("access_key_id = ? AND host_id = ?", in.AccessKeyID, in.HostID).First(&perm).Error
	if err == gorm.ErrRecordNotFound {
		perm = models.HostPermission{
			AccessKeyID:      in.AccessKeyID,
			HostID:           in.HostID,
			PermissionLevel:  level,
			AllowExec:        in.AllowExec,
			AllowSFTPRead:    in.AllowSFTPRead,
			AllowSFTPWrite:   in.AllowSFTPWrite,
			AllowDangerous:   in.AllowDangerous,
			CommandAllowlist: nonNilList(in.CommandAllowlist),
			CommandDenylist:  nonNilList(in.CommandDenylist),
			AllowedPaths:     nonNilList(in.AllowedPaths),
			MaxTimeoutSec:    maxTimeout,
			CreatedBy:        &actorID,
		}
		if err := s.db.Create(&perm).Error; err != nil {
			return nil, err
		}
		return &perm, nil
	} else if err != nil {
		return nil, err
	}

	perm.PermissionLevel = level
	perm.AllowExec = in.AllowExec
	perm.AllowSFTPRead = in.AllowSFTPRead
	perm.AllowSFTPWrite = in.AllowSFTPWrite
	perm.AllowDangerous = in.AllowDangerous
	perm.CommandAllowlist = nonNilList(in.CommandAllowlist)
	perm.CommandDenylist = nonNilList(in.CommandDenylist)
	perm.AllowedPaths = nonNilList(in.AllowedPaths)
	perm.MaxTimeoutSec = maxTimeout
	if err := s.db.Save(&perm).Error; err != nil {
		return nil, err
	}
	return &perm, nil
}

func (s *PermissionService) DeleteHostPermission(id uint) error {
	return s.db.Delete(&models.HostPermission{}, id).Error
}

// GetHostPermission 查询指定访问密钥对指定主机的授权记录。
func (s *PermissionService) GetHostPermission(accessKeyID, hostID uint) (*models.HostPermission, error) {
	var perm models.HostPermission
	if err := s.db.Where("access_key_id = ? AND host_id = ?", accessKeyID, hostID).First(&perm).Error; err != nil {
		return nil, errors.New("当前访问密钥未被授权访问该目标主机")
	}
	return &perm, nil
}

// ListAuthorizedHosts 查询指定访问密钥被授权的全部启用主机及其权限。
type AuthorizedHostItem struct {
	Host       models.SSHHostView    `json:"host"`
	Permission models.HostPermission `json:"permission"`
}

func (s *PermissionService) ListAuthorizedHosts(accessKeyID uint) ([]AuthorizedHostItem, error) {
	var perms []models.HostPermission
	if err := s.db.Where("access_key_id = ?", accessKeyID).Find(&perms).Error; err != nil {
		return nil, err
	}
	if len(perms) == 0 {
		return []AuthorizedHostItem{}, nil
	}
	hostIDs := make([]uint, 0, len(perms))
	for _, p := range perms {
		hostIDs = append(hostIDs, p.HostID)
	}
	var hosts []models.SSHHost
	if err := s.db.Where("id IN ? AND status = 1", hostIDs).Find(&hosts).Error; err != nil {
		return nil, err
	}
	hostMap := map[uint]models.SSHHost{}
	for _, h := range hosts {
		hostMap[h.ID] = h
	}

	result := make([]AuthorizedHostItem, 0, len(perms))
	for _, p := range perms {
		if h, ok := hostMap[p.HostID]; ok {
			result = append(result, AuthorizedHostItem{
				Host:       h.ToView(),
				Permission: p,
			})
		}
	}
	return result, nil
}

// 全局安全规则管理
func (s *PermissionService) ListSecurityRules() ([]models.GlobalSecurityRule, error) {
	var rules []models.GlobalSecurityRule
	err := s.db.Order("id ASC").Find(&rules).Error
	return rules, err
}

func (s *PermissionService) ListActiveSecurityRules() ([]models.GlobalSecurityRule, error) {
	var rules []models.GlobalSecurityRule
	err := s.db.Where("status = 1").Order("id ASC").Find(&rules).Error
	return rules, err
}

func (s *PermissionService) SaveSecurityRule(rule models.GlobalSecurityRule) (*models.GlobalSecurityRule, error) {
	if strings.TrimSpace(rule.Name) == "" || strings.TrimSpace(rule.Pattern) == "" {
		return nil, errors.New("规则名称与匹配模式不能为空")
	}
	if rule.ID > 0 {
		var existing models.GlobalSecurityRule
		if err := s.db.First(&existing, rule.ID).Error; err != nil {
			return nil, errors.New("安全规则不存在")
		}
		existing.Name = strings.TrimSpace(rule.Name)
		existing.RuleType = rule.RuleType
		existing.Pattern = strings.TrimSpace(rule.Pattern)
		existing.MatchMode = rule.MatchMode
		existing.RiskLevel = rule.RiskLevel
		existing.Action = rule.Action
		existing.Description = strings.TrimSpace(rule.Description)
		existing.Status = rule.Status
		if err := s.db.Save(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}
	if rule.Status != 0 {
		rule.Status = 1
	}
	if err := s.db.Create(&rule).Error; err != nil {
		return nil, err
	}
	return &rule, nil
}

func (s *PermissionService) DeleteSecurityRule(id uint) error {
	return s.db.Delete(&models.GlobalSecurityRule{}, id).Error
}

func nonNilList(l models.StringList) models.StringList {
	if l == nil {
		return models.StringList{}
	}
	return l
}
