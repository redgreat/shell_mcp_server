package services

import (
	"errors"
	"strings"
	"time"

	"github.com/redgreat/shell_mcp_server/internal/config"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/sshclient"
	"github.com/redgreat/shell_mcp_server/internal/utils"
	"gorm.io/gorm"
)

type HostService struct {
	db *gorm.DB
}

func NewHostService(db *gorm.DB) *HostService {
	return &HostService{db: db}
}

type SaveHostInput struct {
	Name               string            `json:"name" binding:"required"`
	Host               string            `json:"host" binding:"required"`
	Port               int               `json:"port"`
	Username           string            `json:"username" binding:"required"`
	AuthType           string            `json:"auth_type"`
	Password           string            `json:"password"`
	PrivateKey         string            `json:"private_key"`
	Passphrase         string            `json:"passphrase"`
	HostKeyFingerprint string            `json:"host_key_fingerprint"`
	GroupName          string            `json:"group_name"`
	Tags               models.StringList `json:"tags"`
	DefaultWorkdir     string            `json:"default_workdir"`
	DefaultTimeoutSec  int               `json:"default_timeout_sec"`
	Description        string            `json:"description"`
	Status             int16             `json:"status"`
}

type HostTestResult struct {
	OK                 bool   `json:"ok"`
	Hostname           string `json:"hostname"`
	HostKeyFingerprint string `json:"host_key_fingerprint"`
	LatencyMS          int64  `json:"latency_ms"`
	Message            string `json:"message"`
}

type HostDeletePreview struct {
	HostID              uint   `json:"host_id"`
	HostName            string `json:"host_name"`
	AffectedPermissions int64  `json:"affected_permissions"`
	AffectedAuditLogs   int64  `json:"affected_audit_logs"`
}

func (s *HostService) List(page, pageSize int, keyword, groupName string) ([]models.SSHHostView, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	q := s.db.Model(&models.SSHHost{})
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("name ILIKE ? OR host ILIKE ? OR username ILIKE ? OR description ILIKE ?", like, like, like, like)
	}
	if g := strings.TrimSpace(groupName); g != "" {
		q = q.Where("group_name = ?", g)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var hosts []models.SSHHost
	if err := q.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&hosts).Error; err != nil {
		return nil, 0, err
	}

	views := make([]models.SSHHostView, 0, len(hosts))
	for _, h := range hosts {
		views = append(views, h.ToView())
	}
	return views, total, nil
}

func (s *HostService) ListAllActive() ([]models.SSHHostView, error) {
	var hosts []models.SSHHost
	if err := s.db.Where("status = 1").Order("name ASC").Find(&hosts).Error; err != nil {
		return nil, err
	}
	views := make([]models.SSHHostView, 0, len(hosts))
	for _, h := range hosts {
		views = append(views, h.ToView())
	}
	return views, nil
}

func (s *HostService) GetByID(id uint) (*models.SSHHost, error) {
	var h models.SSHHost
	if err := s.db.First(&h, id).Error; err != nil {
		return nil, errors.New("目标主机不存在")
	}
	return &h, nil
}

func (s *HostService) Create(actorID uint, in SaveHostInput) (*models.SSHHostView, error) {
	if err := normalizeHostInput(&in); err != nil {
		return nil, err
	}
	var exists int64
	s.db.Model(&models.SSHHost{}).Where("name = ?", strings.TrimSpace(in.Name)).Count(&exists)
	if exists > 0 {
		return nil, errors.New("主机名称已存在")
	}

	masterKey := config.AppConfig.Security.MasterKey
	passEnc, err := utils.EncryptSecret(in.Password, masterKey)
	if err != nil {
		return nil, err
	}
	keyEnc, err := utils.EncryptSecret(in.PrivateKey, masterKey)
	if err != nil {
		return nil, err
	}
	phraseEnc, err := utils.EncryptSecret(in.Passphrase, masterKey)
	if err != nil {
		return nil, err
	}

	status := in.Status
	if status != 0 {
		status = 1
	}
	host := models.SSHHost{
		Name:               strings.TrimSpace(in.Name),
		Host:               strings.TrimSpace(in.Host),
		Port:               in.Port,
		Username:           strings.TrimSpace(in.Username),
		AuthType:           in.AuthType,
		PasswordEnc:        passEnc,
		PrivateKeyEnc:      keyEnc,
		PassphraseEnc:      phraseEnc,
		HostKeyFingerprint: strings.TrimSpace(in.HostKeyFingerprint),
		GroupName:          in.GroupName,
		Tags:               in.Tags,
		DefaultWorkdir:     strings.TrimSpace(in.DefaultWorkdir),
		DefaultTimeoutSec:  in.DefaultTimeoutSec,
		Description:        strings.TrimSpace(in.Description),
		Status:             status,
		CreatedBy:          &actorID,
	}
	if err := s.db.Create(&host).Error; err != nil {
		return nil, err
	}
	view := host.ToView()
	return &view, nil
}

func (s *HostService) Update(id uint, in SaveHostInput) (*models.SSHHostView, error) {
	var host models.SSHHost
	if err := s.db.First(&host, id).Error; err != nil {
		return nil, errors.New("目标主机不存在")
	}
	if err := normalizeHostInput(&in); err != nil {
		return nil, err
	}

	masterKey := config.AppConfig.Security.MasterKey
	host.Name = strings.TrimSpace(in.Name)
	host.Host = strings.TrimSpace(in.Host)
	host.Port = in.Port
	host.Username = strings.TrimSpace(in.Username)
	host.AuthType = in.AuthType
	if in.Password != "" {
		enc, err := utils.EncryptSecret(in.Password, masterKey)
		if err != nil {
			return nil, err
		}
		host.PasswordEnc = enc
	}
	if in.PrivateKey != "" {
		enc, err := utils.EncryptSecret(in.PrivateKey, masterKey)
		if err != nil {
			return nil, err
		}
		host.PrivateKeyEnc = enc
	}
	if in.Passphrase != "" {
		enc, err := utils.EncryptSecret(in.Passphrase, masterKey)
		if err != nil {
			return nil, err
		}
		host.PassphraseEnc = enc
	}
	host.HostKeyFingerprint = strings.TrimSpace(in.HostKeyFingerprint)
	host.GroupName = in.GroupName
	if in.Tags != nil {
		host.Tags = in.Tags
	}
	host.DefaultWorkdir = strings.TrimSpace(in.DefaultWorkdir)
	host.DefaultTimeoutSec = in.DefaultTimeoutSec
	host.Description = strings.TrimSpace(in.Description)
	host.Status = in.Status

	if err := s.db.Save(&host).Error; err != nil {
		return nil, err
	}
	view := host.ToView()
	return &view, nil
}

func (s *HostService) Delete(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("host_id = ?", id).Delete(&models.HostPermission{}).Error; err != nil {
			return err
		}
		var host models.SSHHost
		if err := tx.First(&host, id).Error; err != nil {
			return errors.New("目标主机不存在")
		}
		return tx.Delete(&host).Error
	})
}

func (s *HostService) DeletePreview(id uint) (*HostDeletePreview, error) {
	var host models.SSHHost
	if err := s.db.First(&host, id).Error; err != nil {
		return nil, errors.New("目标主机不存在")
	}
	var permCnt, auditCnt int64
	s.db.Model(&models.HostPermission{}).Where("host_id = ?", id).Count(&permCnt)
	s.db.Model(&models.AuditLog{}).Where("host_id = ?", id).Count(&auditCnt)
	return &HostDeletePreview{
		HostID:              host.ID,
		HostName:            host.Name,
		AffectedPermissions: permCnt,
		AffectedAuditLogs:   auditCnt,
	}, nil
}

// TestConnectionByID 使用已保存主机的加密凭据发起 SSH 连通性测试。
func (s *HostService) TestConnectionByID(id uint) (*HostTestResult, error) {
	host, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	params, err := s.DecryptConnectParams(host)
	if err != nil {
		return nil, err
	}
	return runSSHTest(params), nil
}

// TestConnectionWithInput 在新建/编辑前直接用表单参数测试 SSH 连通性。
func (s *HostService) TestConnectionWithInput(in SaveHostInput) (*HostTestResult, error) {
	if err := normalizeHostInput(&in); err != nil {
		return nil, err
	}
	// 若编辑场景未重新输入密码/私钥且传入了已有主机 ID，则复用已保存凭据
	params := sshclient.ConnectParams{
		Host:               strings.TrimSpace(in.Host),
		Port:               in.Port,
		Username:           strings.TrimSpace(in.Username),
		AuthType:           in.AuthType,
		Password:           in.Password,
		PrivateKey:         in.PrivateKey,
		Passphrase:         in.Passphrase,
		HostKeyFingerprint: strings.TrimSpace(in.HostKeyFingerprint),
		ConnectTimeout:     time.Duration(config.AppConfig.SSH.ConnectTimeoutSeconds) * time.Second,
		StrictHostKeyCheck: config.AppConfig.SSH.StrictHostKeyChecking,
	}
	return runSSHTest(params), nil
}

func (s *HostService) DecryptConnectParams(host *models.SSHHost) (sshclient.ConnectParams, error) {
	masterKey := config.AppConfig.Security.MasterKey
	pass, err := utils.DecryptSecret(host.PasswordEnc, masterKey)
	if err != nil {
		return sshclient.ConnectParams{}, errors.New("解密 SSH 密码失败")
	}
	privKey, err := utils.DecryptSecret(host.PrivateKeyEnc, masterKey)
	if err != nil {
		return sshclient.ConnectParams{}, errors.New("解密 SSH 私钥失败")
	}
	phrase, err := utils.DecryptSecret(host.PassphraseEnc, masterKey)
	if err != nil {
		return sshclient.ConnectParams{}, errors.New("解密私钥口令失败")
	}
	return sshclient.ConnectParams{
		Host:               host.Host,
		Port:               host.Port,
		Username:           host.Username,
		AuthType:           host.AuthType,
		Password:           pass,
		PrivateKey:         privKey,
		Passphrase:         phrase,
		HostKeyFingerprint: host.HostKeyFingerprint,
		ConnectTimeout:     time.Duration(config.AppConfig.SSH.ConnectTimeoutSeconds) * time.Second,
		StrictHostKeyCheck: config.AppConfig.SSH.StrictHostKeyChecking,
	}, nil
}

func runSSHTest(p sshclient.ConnectParams) *HostTestResult {
	hostname, fp, latency, err := sshclient.TestConnection(p)
	if err != nil {
		return &HostTestResult{
			OK:                 false,
			HostKeyFingerprint: fp,
			LatencyMS:          latency.Milliseconds(),
			Message:            err.Error(),
		}
	}
	return &HostTestResult{
		OK:                 true,
		Hostname:           hostname,
		HostKeyFingerprint: fp,
		LatencyMS:          latency.Milliseconds(),
		Message:            "SSH 连接成功",
	}
}

func normalizeHostInput(in *SaveHostInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Host = strings.TrimSpace(in.Host)
	in.Username = strings.TrimSpace(in.Username)
	if in.Name == "" || in.Host == "" || in.Username == "" {
		return errors.New("主机名称、地址与 SSH 用户名不能为空")
	}
	if in.Port <= 0 {
		in.Port = 22
	}
	if in.Port > 65535 {
		return errors.New("SSH 端口无效")
	}
	in.AuthType = strings.TrimSpace(in.AuthType)
	if in.AuthType == "" {
		in.AuthType = "password"
	}
	if in.AuthType != "password" && in.AuthType != "private_key" {
		return errors.New("不支持的认证方式，仅支持 password 或 private_key")
	}
	if strings.TrimSpace(in.GroupName) == "" {
		in.GroupName = "default"
	}
	if in.DefaultTimeoutSec <= 0 {
		in.DefaultTimeoutSec = config.AppConfig.SSH.DefaultExecTimeoutSecs
	}
	if in.DefaultTimeoutSec > config.AppConfig.SSH.MaxExecTimeoutSecs {
		in.DefaultTimeoutSec = config.AppConfig.SSH.MaxExecTimeoutSecs
	}
	return nil
}
