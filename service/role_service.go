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
	"github.com/sirupsen/logrus"
)

type RoleService interface {
	CreateRole(request dto.CreateRoleRequest, createdBy int) (*dto.RoleResponse, error)
	GetRoleList(request dto.RoleListRequest) ([]dto.RoleResponse, int64, int64, error)
	GetRoleByUUID(uuid string) (*dto.RoleResponse, error)
	GetRolesByUserType(userType int) (*dto.GetRolesByUserTypeResponse, error)
	UpdateRole(request dto.UpdateRoleRequest, updatedBy int) (*dto.RoleResponse, error)
	DeleteRole(request dto.DeleteRoleRequest, deletedBy int) error
	AssignPermissions(request dto.AssignPermissionsRequest, createdBy int) error
}

type roleService struct {
	roleRepo repository.RoleRepository
}

var RoleServices RoleService

func InitRoleService() {
	RoleServices = NewRoleService(repository.NewRoleRepository())
}

func NewRoleService(roleRepo repository.RoleRepository) RoleService {
	return &roleService{roleRepo: roleRepo}
}

func (s *roleService) CreateRole(request dto.CreateRoleRequest, createdBy int) (*dto.RoleResponse, error) {
	tx := database.CampMgmt.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// Check if slug already exists
	if _, err := s.roleRepo.GetRoleBySlug(request.Slug); err == nil {
		tx.Rollback()
		return nil, fmt.Errorf("role slug already exists")
	}

	// Create role
	role := model.Role{
		UUID:      uuid.New().String(),
		Name:      request.Name,
		Slug:      strings.ToLower(strings.ReplaceAll(request.Slug, " ", "-")),
		UserType:  request.UserType,
		CreatedBy: createdBy,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.roleRepo.CreateRole(tx, &role); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	return s.GetRoleByUUID(role.UUID)
}

func (s *roleService) GetRoleList(request dto.RoleListRequest) ([]dto.RoleResponse, int64, int64, error) {
	return s.roleRepo.GetRoleList(request)
}

func (s *roleService) GetRoleByUUID(uuid string) (*dto.RoleResponse, error) {
	role, err := s.roleRepo.GetRoleByUUID(uuid)
	if err != nil {
		return nil, err
	}

	// Fetch permissions
	permissions, err := s.roleRepo.GetRolePermissions(role.ID)
	if err != nil {
		logrus.Error("Failed to fetch role permissions:", err)
		permissions = []dto.RolePermissionResponse{}
	}

	// Build response
	response := &dto.RoleResponse{
		ID:          role.ID,
		UUID:        role.UUID,
		Name:        role.Name,
		Slug:        role.Slug,
		UserType:    role.UserType,
		Permissions: permissions,
		CreatedBy:   role.CreatedBy,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}

	return response, nil
}

func (s *roleService) GetRolesByUserType(userType int) (*dto.GetRolesByUserTypeResponse, error) {
	roles, err := s.roleRepo.GetRolesByUserType(userType)
	if err != nil {
		return nil, err
	}

	return &dto.GetRolesByUserTypeResponse{
		Roles: roles,
	}, nil
}

func (s *roleService) UpdateRole(request dto.UpdateRoleRequest, updatedBy int) (*dto.RoleResponse, error) {
	tx := database.CampMgmt.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// Get existing role
	role, err := s.roleRepo.GetRoleByUUID(request.UUID)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("role not found")
	}

	// Check slug uniqueness (if changed)
	newSlug := strings.ToLower(strings.ReplaceAll(request.Slug, " ", "-"))
	if role.Slug != newSlug {
		if _, err := s.roleRepo.GetRoleBySlug(newSlug); err == nil {
			tx.Rollback()
			return nil, fmt.Errorf("role slug already exists")
		}
	}

	// Update role fields
	role.Name = request.Name
	role.Slug = newSlug
	role.UserType = request.UserType
	role.UpdatedBy = updatedBy
	role.UpdatedAt = time.Now()

	if err := s.roleRepo.UpdateRole(tx, role); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	return s.GetRoleByUUID(role.UUID)
}

func (s *roleService) DeleteRole(request dto.DeleteRoleRequest, deletedBy int) error {
	return s.roleRepo.DeleteRole(request.UUID, deletedBy)
}

func (s *roleService) AssignPermissions(request dto.AssignPermissionsRequest, createdBy int) error {
	tx := database.CampMgmt.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// Get role
	role, err := s.roleRepo.GetRoleByUUID(request.RoleUUID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("role not found")
	}

	// Assign permissions
	if err := s.roleRepo.AssignPermissionsToRole(tx, role.ID, request.Permissions, createdBy); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}
