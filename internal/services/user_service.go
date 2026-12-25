package services

import (
	"errors"
	"strings"

	"github.com/redgreat/shell_mcp_server/internal/models"
	"github.com/redgreat/shell_mcp_server/internal/utils"
	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

type CreateUserInput struct {
	Username    string `json:"username" binding:"required"`
	Password    string `json:"password" binding:"required"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	RoleCode    string `json:"role_code" binding:"required"`
	Status      int16  `json:"status"`
}

type UpdateUserInput struct {
	DisplayName *string `json:"display_name"`
	Email       *string `json:"email"`
	RoleCode    *string `json:"role_code"`
	Status      *int16  `json:"status"`
}

func (s *UserService) List(page, pageSize int, keyword string) ([]models.UserView, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	q := s.db.Model(&models.User{})
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("username ILIKE ? OR display_name ILIKE ? OR email ILIKE ?", like, like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var users []models.User
	if err := q.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	roleNames := map[string]string{}
	var roles []models.Role
	s.db.Find(&roles)
	for _, r := range roles {
		roleNames[r.Code] = r.Name
	}

	items := make([]models.UserView, 0, len(users))
	for _, u := range users {
		rn := roleNames[u.RoleCode]
		if rn == "" {
			rn = u.RoleCode
		}
		items = append(items, models.UserView{
			User:            u,
			RoleName:        rn,
			PermissionCodes: nil,
		})
	}
	return items, total, nil
}

func (s *UserService) Create(in CreateUserInput) (*models.User, error) {
	username := strings.TrimSpace(in.Username)
	if username == "" || len(in.Password) < 6 {
		return nil, errors.New("用户名不能为空且密码至少 6 位")
	}

	var roleCount int64
	s.db.Model(&models.Role{}).Where("code = ?", in.RoleCode).Count(&roleCount)
	if roleCount == 0 {
		return nil, errors.New("指定的角色不存在")
	}

	var exists int64
	s.db.Model(&models.User{}).Where("username = ?", username).Count(&exists)
	if exists > 0 {
		return nil, errors.New("用户名已存在")
	}

	hash, err := utils.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	status := in.Status
	if status != 0 {
		status = 1
	}

	user := models.User{
		Username:     username,
		PasswordHash: hash,
		DisplayName:  strings.TrimSpace(in.DisplayName),
		Email:        strings.TrimSpace(in.Email),
		RoleCode:     strings.TrimSpace(in.RoleCode),
		Status:       status,
		TokenVersion: 1,
	}
	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) Update(targetID uint, in UpdateUserInput) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, targetID).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	updates := map[string]interface{}{}
	needKick := false

	if in.DisplayName != nil {
		updates["display_name"] = strings.TrimSpace(*in.DisplayName)
	}
	if in.Email != nil {
		updates["email"] = strings.TrimSpace(*in.Email)
	}
	if in.RoleCode != nil {
		code := strings.TrimSpace(*in.RoleCode)
		var cnt int64
		s.db.Model(&models.Role{}).Where("code = ?", code).Count(&cnt)
		if cnt == 0 {
			return nil, errors.New("目标角色不存在")
		}
		if code != user.RoleCode {
			updates["role_code"] = code
			needKick = true
		}
	}
	if in.Status != nil {
		st := int16(0)
		if *in.Status == 1 {
			st = 1
		}
		if user.RoleCode == "admin" && user.Username == "admin" && st == 0 {
			return nil, errors.New("默认系统管理员 admin 不可禁用")
		}
		if st != user.Status {
			updates["status"] = st
			needKick = true
		}
	}
	if needKick {
		updates["token_version"] = gorm.Expr("token_version + 1")
		s.db.Model(&models.UserSession{}).Where("user_id = ?", targetID).Update("revoked", true)
	}

	if len(updates) > 0 {
		if err := s.db.Model(&user).Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	_ = s.db.First(&user, targetID).Error
	return &user, nil
}

func (s *UserService) ResetPassword(targetID uint, newPassword string) error {
	if len(newPassword) < 6 {
		return errors.New("新密码长度不能少于 6 位")
	}
	var user models.User
	if err := s.db.First(&user, targetID).Error; err != nil {
		return errors.New("用户不存在")
	}
	hash, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}
	s.db.Model(&models.UserSession{}).Where("user_id = ?", targetID).Update("revoked", true)
	return s.db.Model(&user).Updates(map[string]interface{}{
		"password_hash": hash,
		"token_version": gorm.Expr("token_version + 1"),
	}).Error
}

func (s *UserService) Delete(actorID, targetID uint) error {
	if actorID == targetID {
		return errors.New("不能删除当前登录的账号")
	}
	var user models.User
	if err := s.db.First(&user, targetID).Error; err != nil {
		return errors.New("用户不存在")
	}
	if user.Username == "admin" {
		return errors.New("系统默认管理员 admin 不可删除")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		tx.Model(&models.UserSession{}).Where("user_id = ?", targetID).Update("revoked", true)
		return tx.Delete(&user).Error
	})
}
