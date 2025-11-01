package repository

import (
	"cmrf-campmgmt-backend/database"
	"cmrf-campmgmt-backend/dto"
	"cmrf-campmgmt-backend/model"
	"fmt"
	"strings"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type RoleRepository interface {
	CreateRole(tx *gorm.DB, role *model.Role) error
	GetRoleByUUID(uuid string) (*model.Role, error)
	GetRoleBySlug(slug string) (*model.Role, error)
	GetRoleList(request dto.RoleListRequest) ([]dto.RoleResponse, int64, int64, error)
	GetRolesByUserType(userType int) ([]dto.RoleBasic, error)
	UpdateRole(tx *gorm.DB, role *model.Role) error
	DeleteRole(uuid string, deletedBy int) error
	AssignPermissionsToRole(tx *gorm.DB, roleID int, permissions []dto.AssignPermissionItem, createdBy int) error
	GetRolePermissions(roleID int) ([]dto.RolePermissionResponse, error)
}

type roleRepository struct{}

func NewRoleRepository() RoleRepository {
	return &roleRepository{}
}

func (r *roleRepository) CreateRole(tx *gorm.DB, role *model.Role) error {
	if err := tx.Create(role).Error; err != nil {
		logrus.Error("Failed to create role:", err)
		return fmt.Errorf("failed to create role: %w", err)
	}
	return nil
}

func (r *roleRepository) GetRoleByUUID(uuid string) (*model.Role, error) {
	var role model.Role
	if err := database.CampMgmt.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetRoleBySlug(slug string) (*model.Role, error) {
	var role model.Role
	if err := database.CampMgmt.Where("slug = ? AND deleted_at IS NULL", slug).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetRoleList(request dto.RoleListRequest) ([]dto.RoleResponse, int64, int64, error) {
	var roles []dto.RoleResponse
	var totalCount int64
	var filteredCount int64

	baseQuery := database.CampMgmt.Model(&model.Role{}).Where("deleted_at IS NULL")
	if err := baseQuery.Count(&totalCount).Error; err != nil {
		return nil, 0, 0, err
	}

	filteredQuery := database.CampMgmt.
		Model(&model.Role{}).
		Select(`
            roles.id,
            roles.uuid,
            roles.name,
            roles.slug,
            roles.user_type,
            roles.created_by,
            roles.created_at,
            roles.updated_at,
            utm.label AS user_type_label,
            creator.name AS created_by_name
        `).
		Joins("LEFT JOIN user_type_master utm ON utm.id = roles.user_type").
		Joins("LEFT JOIN users creator ON creator.id = roles.created_by").
		Where("roles.deleted_at IS NULL")

	if request.Search != "" {
		searchTerm := "%" + strings.ToLower(request.Search) + "%"
		filteredQuery = filteredQuery.Where("LOWER(roles.name) LIKE ? OR LOWER(roles.slug) LIKE ?", searchTerm, searchTerm)
	}

	if request.UserType > 0 {
		filteredQuery = filteredQuery.Where("roles.user_type = ?", request.UserType)
	}

	if err := filteredQuery.Count(&filteredCount).Error; err != nil {
		return nil, 0, 0, err
	}

	sortBy := "roles.created_at"
	if request.SortBy != "" {
		sortBy = "roles." + request.SortBy
	}
	sortOrder := "DESC"
	if strings.ToUpper(request.SortOrder) == "ASC" {
		sortOrder = "ASC"
	}
	filteredQuery = filteredQuery.Order(fmt.Sprintf("%s %s", sortBy, sortOrder))

	filteredQuery = filteredQuery.Offset(request.Offset).Limit(request.Limit)

	if err := filteredQuery.Find(&roles).Error; err != nil {
		return nil, 0, 0, err
	}

	for i, role := range roles {
		permissions, err := r.GetRolePermissions(role.ID)
		if err != nil {
			logrus.Error("Failed to fetch role permissions:", err)
			continue
		}
		roles[i].Permissions = permissions
	}

	return roles, totalCount, filteredCount, nil
}

func (r *roleRepository) GetRolesByUserType(userType int) ([]dto.RoleBasic, error) {
	var roles []dto.RoleBasic
	err := database.CampMgmt.
		Model(&model.Role{}).
		Select("id, uuid, name, slug").
		Where("user_type = ? AND deleted_at IS NULL", userType).
		Order("name ASC").
		Find(&roles).Error

	if err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *roleRepository) UpdateRole(tx *gorm.DB, role *model.Role) error {
	if err := tx.Save(role).Error; err != nil {
		logrus.Error("Failed to update role:", err)
		return fmt.Errorf("failed to update role: %w", err)
	}
	return nil
}

func (r *roleRepository) DeleteRole(uuid string, deletedBy int) error {
	if err := database.CampMgmt.Model(&model.Role{}).
		Where("uuid = ?", uuid).
		Updates(map[string]interface{}{
			"deleted_at": gorm.Expr("NOW()"),
			"updated_by": deletedBy,
		}).Error; err != nil {
		return fmt.Errorf("failed to delete role: %w", err)
	}
	return nil
}

func (r *roleRepository) AssignPermissionsToRole(tx *gorm.DB, roleID int, permissions []dto.AssignPermissionItem, createdBy int) error {
	// Delete existing permissions
	if err := tx.Where("role_id = ?", roleID).Delete(&model.RolePermission{}).Error; err != nil {
		return fmt.Errorf("failed to delete existing permissions: %w", err)
	}

	// Assign new permissions
	for _, perm := range permissions {
		for _, permID := range perm.PermissionIDs {
			rolePermission := model.RolePermission{
				RoleID:       roleID,
				MenuID:       perm.MenuID,
				PermissionID: permID,
				CreatedBy:    createdBy,
			}
			if err := tx.Create(&rolePermission).Error; err != nil {
				return fmt.Errorf("failed to assign permission: %w", err)
			}
		}
	}
	return nil
}

func (r *roleRepository) GetRolePermissions(roleID int) ([]dto.RolePermissionResponse, error) {
	type PermissionDetail struct {
		MenuID         int
		MenuName       string
		MenuSlug       string
		PermissionID   int
		PermissionName string
	}

	var permDetails []PermissionDetail
	err := database.CampMgmt.Raw(`
        SELECT 
            m.id AS menu_id,
            m.name AS menu_name,
            m.slug AS menu_slug,
            p.id AS permission_id,
            p.permission_name
        FROM role_permissions rp
        INNER JOIN menus m ON m.id = rp.menu_id
        INNER JOIN permissions p ON p.id = rp.permission_id
        WHERE rp.role_id = ?
        AND m.deleted_at IS NULL
        AND p.deleted_at IS NULL
        AND rp.deleted_at IS NULL
        ORDER BY m.menu_order, p.permission_name
    `, roleID).Scan(&permDetails).Error

	if err != nil {
		return nil, err
	}

	// Group by menu
	menuMap := make(map[int]*dto.RolePermissionResponse)
	for _, pd := range permDetails {
		if _, exists := menuMap[pd.MenuID]; !exists {
			menuMap[pd.MenuID] = &dto.RolePermissionResponse{
				MenuID:         pd.MenuID,
				MenuName:       pd.MenuName,
				MenuSlug:       pd.MenuSlug,
				PermissionIDs:  []int{},
				PermissionList: []string{},
			}
		}
		menuMap[pd.MenuID].PermissionIDs = append(menuMap[pd.MenuID].PermissionIDs, pd.PermissionID)
		menuMap[pd.MenuID].PermissionList = append(menuMap[pd.MenuID].PermissionList, pd.PermissionName)
	}

	var permissions []dto.RolePermissionResponse
	for _, perm := range menuMap {
		permissions = append(permissions, *perm)
	}

	return permissions, nil
}
