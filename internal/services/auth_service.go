package services

import (
	"errors"
	"strings"
	"time"

	"github.com/redgreat/shell_mcp_server/internal/config"
	"github.com/redgreat/shell_mcp_server/internal/middleware"
	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/utils"
	"gorm.io/gorm"
)

type AuthService struct {
	db *gorm.DB
}

func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{db: db}
}

type LoginResult struct {
	Token       string          `json:"token"`
	ExpiresAt   time.Time       `json:"expires_at"`
	User        models.UserView `json:"user"`
}

// Login 校验用户名密码，签发 JWT 并落库 user_sessions。
func (s *AuthService) Login(username, password, clientIP string) (*LoginResult, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, errors.New("用户名和密码不能为空")
	}

	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, errors.New("用户名或密码错误")
	}
	if user.Status != 1 {
		return nil, errors.New("账号已被禁用，请联系管理员")
	}
	if !utils.VerifyPassword(password, user.PasswordHash) {
		return nil, errors.New("用户名或密码错误")
	}

	tokenStr, jti, expiresAt, err := utils.GenerateJWT(
		config.AppConfig.Security.JWTSecret,
		user.ID,
		user.Username,
		user.RoleCode,
		user.TokenVersion,
		config.AppConfig.Security.JWTExpireDuration(),
	)
	if err != nil {
		return nil, err
	}

	sess := models.UserSession{
		UserID:    user.ID,
		TokenJTI:  jti,
		ClientIP:  clientIP,
		ExpiresAt: expiresAt,
		Revoked:   false,
	}
	if err := s.db.Create(&sess).Error; err != nil {
		return nil, err
	}

	now := time.Now()
	s.db.Model(&user).Update("last_login_at", now)
	user.LastLoginAt = &now

	view := s.buildUserView(user)
	return &LoginResult{
		Token:     tokenStr,
		ExpiresAt: expiresAt,
		User:      view,
	}, nil
}

// Logout 吊销当前登录会话。
func (s *AuthService) Logout(jti string) error {
	if jti == "" {
		return nil
	}
	return s.db.Model(&models.UserSession{}).Where("token_jti = ?", jti).Update("revoked", true).Error
}

// GetProfile 获取当前登录用户的详细信息与权限列表。
func (s *AuthService) GetProfile(userID uint) (*models.UserView, error) {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, errors.New("用户不存在")
	}
	view := s.buildUserView(user)
	return &view, nil
}

// ChangePassword 用户自助修改密码，并自增 token_version 强制其他旧会话失效。
func (s *AuthService) ChangePassword(userID uint, oldPassword, newPassword, currentJTI string) error {
	if len(newPassword) < 6 {
		return errors.New("新密码长度不能少于 6 位")
	}
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("用户不存在")
	}
	if !utils.VerifyPassword(oldPassword, user.PasswordHash) {
		return errors.New("原密码不正确")
	}
	newHash, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}
	// 吊销除当前会话外的所有旧会话
	s.db.Model(&models.UserSession{}).Where("user_id = ? AND token_jti <> ?", userID, currentJTI).Update("revoked", true)
	return s.db.Model(&user).Updates(map[string]interface{}{
		"password_hash": newHash,
		"token_version": gorm.Expr("token_version + 1"),
	}).Error
}

func (s *AuthService) buildUserView(user models.User) models.UserView {
	roleName := user.RoleCode
	var role models.Role
	if err := s.db.Where("code = ?", user.RoleCode).First(&role).Error; err == nil {
		roleName = role.Name
	}
	perms := middleware.LoadUserPermissionCodes(s.db, user.RoleCode)
	if perms == nil {
		perms = []string{}
	}
	return models.UserView{
		User:            user,
		RoleName:        roleName,
		PermissionCodes: perms,
	}
}
