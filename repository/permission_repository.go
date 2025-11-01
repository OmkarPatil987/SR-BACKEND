package repository

import (
	"cmrf-campmgmt-backend/database"
	"cmrf-campmgmt-backend/dto"
	"cmrf-campmgmt-backend/model"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type PermissionRepository interface {
	CreatePermission(tx *gorm.DB, permission *model.Permission) error
	GetPermissionByUUID(uuid string) (*model.Permission, error)
	GetPermissionBySlug(slug string) (*model.Permission, error)
	GetPermissionList(request dto.PermissionListRequest) ([]dto.PermissionResponse, int64, int64, error)
	GetPermissionsByMenu(menuID int) ([]dto.PermissionResponse, error)
	UpdatePermission(tx *gorm.DB, permission *model.Permission) error
	DeletePermission(uuid string) error
	BulkCreatePermissions(tx *gorm.DB, menuID int, permissions []dto.BulkPermissionItem, createdBy int) error
}

type permissionRepository struct{}

func NewPermissionRepository() PermissionRepository {
	return &permissionRepository{}
}

func (r *permissionRepository) CreatePermission(tx *gorm.DB, permission *model.Permission) error {
	if err := tx.Create(permission).Error; err != nil {
		logrus.Error("Failed to create permission:", err)
		return fmt.Errorf("failed to create permission: %w", err)
	}
	return nil
}

func (r *permissionRepository) GetPermissionByUUID(uuid string) (*model.Permission, error) {
	var permission model.Permission
	if err := database.CampMgmt.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&permission).Error; err != nil {
		return nil, err
	}
	return &permission, nil
}

func (r *permissionRepository) GetPermissionBySlug(slug string) (*model.Permission, error) {
	var permission model.Permission
	if err := database.CampMgmt.Where("slug = ? AND deleted_at IS NULL", slug).First(&permission).Error; err != nil {
		return nil, err
	}
	return &permission, nil
}

func (r *permissionRepository) GetPermissionList(request dto.PermissionListRequest) ([]dto.PermissionResponse, int64, int64, error) {
	var permissions []dto.PermissionResponse
	var totalCount int64
	var filteredCount int64

	baseQuery := database.CampMgmt.Model(&model.Permission{}).Where("deleted_at IS NULL")
	if err := baseQuery.Count(&totalCount).Error; err != nil {
		return nil, 0, 0, err
	}

	filteredQuery := database.CampMgmt.
		Model(&model.Permission{}).
		Select(`
            permissions.id,
            permissions.uuid,
            permissions.menu_id,
            permissions.permission_name,
            permissions.slug,
            permissions.created_at,
            menus.name AS menu_name
        `).
		Joins("LEFT JOIN menus ON menus.id = permissions.menu_id").
		Where("permissions.deleted_at IS NULL")

	if request.Search != "" {
		searchTerm := "%" + strings.ToLower(request.Search) + "%"
		filteredQuery = filteredQuery.Where("LOWER(permissions.permission_name) LIKE ? OR LOWER(permissions.slug) LIKE ?", searchTerm, searchTerm)
	}

	if request.MenuID > 0 {
		filteredQuery = filteredQuery.Where("permissions.menu_id = ?", request.MenuID)
	}

	if err := filteredQuery.Count(&filteredCount).Error; err != nil {
		return nil, 0, 0, err
	}

	sortBy := "permissions.created_at"
	if request.SortBy != "" {
		sortBy = "permissions." + request.SortBy
	}
	sortOrder := "DESC"
	if strings.ToUpper(request.SortOrder) == "ASC" {
		sortOrder = "ASC"
	}
	filteredQuery = filteredQuery.Order(fmt.Sprintf("%s %s", sortBy, sortOrder))

	filteredQuery = filteredQuery.Offset(request.Offset).Limit(request.Limit)

	if err := filteredQuery.Find(&permissions).Error; err != nil {
		return nil, 0, 0, err
	}

	return permissions, totalCount, filteredCount, nil
}

func (r *permissionRepository) GetPermissionsByMenu(menuID int) ([]dto.PermissionResponse, error) {
	var permissions []dto.PermissionResponse
	err := database.CampMgmt.
		Model(&model.Permission{}).
		Select(`
            permissions.id,
            permissions.uuid,
            permissions.menu_id,
            permissions.permission_name,
            permissions.slug,
            permissions.created_at,
            menus.name AS menu_name
        `).
		Joins("LEFT JOIN menus ON menus.id = permissions.menu_id").
		Where("permissions.menu_id = ? AND permissions.deleted_at IS NULL", menuID).
		Order("permissions.permission_name ASC").
		Find(&permissions).Error

	if err != nil {
		return nil, err
	}
	return permissions, nil
}

func (r *permissionRepository) UpdatePermission(tx *gorm.DB, permission *model.Permission) error {
	if err := tx.Save(permission).Error; err != nil {
		logrus.Error("Failed to update permission:", err)
		return fmt.Errorf("failed to update permission: %w", err)
	}
	return nil
}

func (r *permissionRepository) DeletePermission(uuid string) error {
	if err := database.CampMgmt.Model(&model.Permission{}).
		Where("uuid = ?", uuid).
		Update("deleted_at", gorm.Expr("NOW()")).Error; err != nil {
		return fmt.Errorf("failed to delete permission: %w", err)
	}
	return nil
}

func (r *permissionRepository) BulkCreatePermissions(tx *gorm.DB, menuID int, permissions []dto.BulkPermissionItem, createdBy int) error {
	for _, perm := range permissions {
		permission := model.Permission{
			UUID:           generateUUID(),
			MenuID:         menuID,
			PermissionName: perm.Name,
			Slug:           perm.Slug,
			CreatedBy:      createdBy,
		}
		if err := tx.Create(&permission).Error; err != nil {
			return fmt.Errorf("failed to create permission %s: %w", perm.Name, err)
		}
	}
	return nil
}

func generateUUID() string {
	return uuid.New().String()
}
