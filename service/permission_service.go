package service

import (
	"cmrf-campmgmt-backend/database"
	"cmrf-campmgmt-backend/dto"
	"cmrf-campmgmt-backend/model"
	"cmrf-campmgmt-backend/repository"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type PermissionService interface {
	CreatePermission(request dto.CreatePermissionRequest, createdBy int) (*dto.PermissionResponse, error)
	GetPermissionList(request dto.PermissionListRequest) ([]dto.PermissionResponse, int64, int64, error)
	GetPermissionsByMenu(menuID int) (*dto.GetPermissionsByMenuResponse, error)
	GetPermissionByUUID(uuid string) (*dto.PermissionResponse, error)
	UpdatePermission(request dto.UpdatePermissionRequest) (*dto.PermissionResponse, error)
	DeletePermission(request dto.DeletePermissionRequest) error
	BulkCreatePermissions(request dto.BulkCreatePermissionsRequest, createdBy int) error
}

type permissionService struct {
	permissionRepo repository.PermissionRepository
}

var PermissionServices PermissionService

func InitPermissionService() {
	PermissionServices = NewPermissionService(repository.NewPermissionRepository())
}

func NewPermissionService(permissionRepo repository.PermissionRepository) PermissionService {
	return &permissionService{permissionRepo: permissionRepo}
}

func (s *permissionService) CreatePermission(request dto.CreatePermissionRequest, createdBy int) (*dto.PermissionResponse, error) {
	tx := database.CampMgmt.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// Check if slug already exists
	if _, err := s.permissionRepo.GetPermissionBySlug(request.Slug); err == nil {
		tx.Rollback()
		return nil, fmt.Errorf("permission slug already exists")
	}

	// Create permission
	permission := model.Permission{
		UUID:           uuid.New().String(),
		MenuID:         request.MenuID,
		PermissionName: request.PermissionName,
		Slug:           strings.ToLower(strings.ReplaceAll(request.Slug, " ", "-")),
		CreatedBy:      createdBy,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.permissionRepo.CreatePermission(tx, &permission); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	return s.GetPermissionByUUID(permission.UUID)
}

func (s *permissionService) GetPermissionList(request dto.PermissionListRequest) ([]dto.PermissionResponse, int64, int64, error) {
	return s.permissionRepo.GetPermissionList(request)
}

func (s *permissionService) GetPermissionsByMenu(menuID int) (*dto.GetPermissionsByMenuResponse, error) {
	permissions, err := s.permissionRepo.GetPermissionsByMenu(menuID)
	if err != nil {
		return nil, err
	}

	return &dto.GetPermissionsByMenuResponse{
		Permissions: permissions,
	}, nil
}

func (s *permissionService) GetPermissionByUUID(uuid string) (*dto.PermissionResponse, error) {
	permission, err := s.permissionRepo.GetPermissionByUUID(uuid)
	if err != nil {
		return nil, err
	}

	// Build response
	response := &dto.PermissionResponse{
		ID:             permission.ID,
		UUID:           permission.UUID,
		MenuID:         permission.MenuID,
		PermissionName: permission.PermissionName,
		Slug:           permission.Slug,
		CreatedAt:      permission.CreatedAt,
	}

	return response, nil
}

func (s *permissionService) UpdatePermission(request dto.UpdatePermissionRequest) (*dto.PermissionResponse, error) {
	tx := database.CampMgmt.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// Get existing permission
	permission, err := s.permissionRepo.GetPermissionByUUID(request.UUID)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("permission not found")
	}

	// Check slug uniqueness (if changed)
	newSlug := strings.ToLower(strings.ReplaceAll(request.Slug, " ", "-"))
	if permission.Slug != newSlug {
		if _, err := s.permissionRepo.GetPermissionBySlug(newSlug); err == nil {
			tx.Rollback()
			return nil, fmt.Errorf("permission slug already exists")
		}
	}

	// Update permission fields
	permission.MenuID = request.MenuID
	permission.PermissionName = request.PermissionName
	permission.Slug = newSlug
	permission.UpdatedAt = time.Now()

	if err := s.permissionRepo.UpdatePermission(tx, permission); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	return s.GetPermissionByUUID(permission.UUID)
}

func (s *permissionService) DeletePermission(request dto.DeletePermissionRequest) error {
	return s.permissionRepo.DeletePermission(request.UUID)
}

func (s *permissionService) BulkCreatePermissions(request dto.BulkCreatePermissionsRequest, createdBy int) error {
	tx := database.CampMgmt.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	var bulkPerms []dto.BulkPermissionItem
	for _, permName := range request.Permissions {
		slug := strings.ToLower(strings.ReplaceAll(permName, " ", "-"))
		bulkPerms = append(bulkPerms, dto.BulkPermissionItem{
			Name: permName,
			Slug: slug,
		})
	}

	if err := s.permissionRepo.BulkCreatePermissions(tx, request.MenuID, bulkPerms, createdBy); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}
