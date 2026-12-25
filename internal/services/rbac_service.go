package services

import (
	"errors"
	"strings"

	"github.com/redgreat/shell_mcp_server/internal/models"
	"gorm.io/gorm"
)

type RBACService struct {
	db *gorm.DB
}

func NewRBACService(db *gorm.DB) *RBACService {
	return &RBACService{db: db}
}

func (s *RBACService) ListRoles() ([]models.RoleView, error) {
	var roles []models.Role
	if err := s.db.Order("id ASC").Find(&roles).Error; err != nil {
		return nil, err
	}

	var allPerms []models.Permission
	if err := s.db.Order("module ASC, id ASC").Find(&allPerms).Error; err != nil {
		return nil, err
	}
	permByID := make(map[uint]models.Permission, len(allPerms))
	for _, p := range allPerms {
		permByID[p.ID] = p
	}

	views := make([]models.RoleView, 0, len(roles))
	for _, r := range roles {
		var permIDs []uint
		s.db.Model(&models.RolePermission{}).Where("role_id = ?", r.ID).Pluck("permission_id", &permIDs)

		perms := make([]models.Permission, 0, len(permIDs))
		for _, pid := range permIDs {
			if p, ok := permByID[pid]; ok {
				perms = append(perms, p)
			}
		}

		var userCount int64
		s.db.Model(&models.User{}).Where("role_code = ?", r.Code).Count(&userCount)

		views = append(views, models.RoleView{
			Role:        r,
			Permissions: perms,
			UserCount:   userCount,
		})
	}
	return views, nil
}

func (s *RBACService) ListPermissions() ([]models.Permission, error) {
	var perms []models.Permission
	err := s.db.Order("module ASC, id ASC").Find(&perms).Error
	return perms, err
}

type SaveRoleInput struct {
	Code            string   `json:"code" binding:"required"`
	Name            string   `json:"name" binding:"required"`
	Description     string   `json:"description"`
	PermissionIDs   []uint   `json:"permission_ids"`
	PermissionCodes []string `json:"permission_codes"`
}

func (s *RBACService) CreateRole(in SaveRoleInput) (*models.Role, error) {
	code := strings.TrimSpace(strings.ToLower(in.Code))
	if code == "" || strings.TrimSpace(in.Name) == "" {
		return nil, errors.New("角色编码和名称不能为空")
	}

	var exists int64
	s.db.Model(&models.Role{}).Where("code = ?", code).Count(&exists)
	if exists > 0 {
		return nil, errors.New("角色编码已存在")
	}

	role := models.Role{
		Code:        code,
		Name:        strings.TrimSpace(in.Name),
		Description: strings.TrimSpace(in.Description),
		IsSystem:    false,
	}
	if err := s.db.Create(&role).Error; err != nil {
		return nil, err
	}
	if err := s.bindRolePermissions(role.ID, in.PermissionIDs, in.PermissionCodes); err != nil {
		return nil, err
	}
	return &role, nil
}

func (s *RBACService) UpdateRole(id uint, in SaveRoleInput) error {
	var role models.Role
	if err := s.db.First(&role, id).Error; err != nil {
		return errors.New("角色不存在")
	}
	role.Name = strings.TrimSpace(in.Name)
	role.Description = strings.TrimSpace(in.Description)
	if err := s.db.Save(&role).Error; err != nil {
		return err
	}
	if role.IsSystem && role.Code == "admin" {
		return nil
	}
	return s.bindRolePermissions(role.ID, in.PermissionIDs, in.PermissionCodes)
}

func (s *RBACService) DeleteRole(id uint) error {
	var role models.Role
	if err := s.db.First(&role, id).Error; err != nil {
		return errors.New("角色不存在")
	}
	if role.IsSystem {
		return errors.New("系统内置角色不可删除")
	}
	var userCount int64
	s.db.Model(&models.User{}).Where("role_code = ?", role.Code).Count(&userCount)
	if userCount > 0 {
		return errors.New("该角色下仍有关联账号，请先调整账号角色后再删除")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", role.ID).Delete(&models.RolePermission{}).Error; err != nil {
			return err
		}
		return tx.Delete(&role).Error
	})
}

func (s *RBACService) bindRolePermissions(roleID uint, permIDs []uint, permCodes []string) error {
	idSet := make(map[uint]struct{}, len(permIDs))
	for _, id := range permIDs {
		idSet[id] = struct{}{}
	}
	if len(permCodes) > 0 {
		var dbIDs []uint
		s.db.Model(&models.Permission{}).Where("code IN ?", permCodes).Pluck("id", &dbIDs)
		for _, id := range dbIDs {
			idSet[id] = struct{}{}
		}
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&models.RolePermission{}).Error; err != nil {
			return err
		}
		for pid := range idSet {
			if err := tx.Create(&models.RolePermission{RoleID: roleID, PermissionID: pid}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
