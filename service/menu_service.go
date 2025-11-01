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

type MenuService interface {
	CreateMenu(request dto.CreateMenuRequest, createdBy int) (*dto.MenuResponse, error)
	GetMenuList(request dto.MenuListRequest) ([]dto.MenuResponse, int64, int64, error)
	GetMenuTree() ([]dto.MenuResponse, error)
	GetMenuByUUID(uuid string) (*dto.MenuResponse, error)
	UpdateMenu(request dto.UpdateMenuRequest, updatedBy int) (*dto.MenuResponse, error)
	DeleteMenu(request dto.DeleteMenuRequest, deletedBy int) error
}

type menuService struct {
	menuRepo repository.MenuRepository
}

var MenuServices MenuService

func InitMenuService() {
	MenuServices = NewMenuService(repository.NewMenuRepository())
}

func NewMenuService(menuRepo repository.MenuRepository) MenuService {
	return &menuService{menuRepo: menuRepo}
}

func (s *menuService) CreateMenu(request dto.CreateMenuRequest, createdBy int) (*dto.MenuResponse, error) {
	tx := database.CampMgmt.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// Check if slug already exists
	if _, err := s.menuRepo.GetMenuBySlug(request.Slug); err == nil {
		tx.Rollback()
		return nil, fmt.Errorf("menu slug already exists")
	}

	// Create menu
	menu := model.Menu{
		UUID:         uuid.New().String(),
		Name:         request.Name,
		Slug:         strings.ToLower(strings.ReplaceAll(request.Slug, " ", "-")),
		Icon:         request.Icon,
		ParentID:     request.ParentID,
		URL:          request.URL,
		MenuOrder:    request.MenuOrder,
		IsNavigation: request.IsNavigation,
		UserType:     request.UserType,
		CreatedBy:    createdBy,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.menuRepo.CreateMenu(tx, &menu); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	return s.GetMenuByUUID(menu.UUID)
}

func (s *menuService) GetMenuList(request dto.MenuListRequest) ([]dto.MenuResponse, int64, int64, error) {
	return s.menuRepo.GetMenuList(request)
}

func (s *menuService) GetMenuTree() ([]dto.MenuResponse, error) {
	return s.menuRepo.GetMenuTree()
}

func (s *menuService) GetMenuByUUID(uuid string) (*dto.MenuResponse, error) {
	menu, err := s.menuRepo.GetMenuByUUID(uuid)
	if err != nil {
		return nil, err
	}

	// Fetch permissions as []string (CHANGED)
	permissions, err := s.menuRepo.GetMenuPermissions(menu.ID)
	if err != nil {
		logrus.Error("Failed to fetch menu permissions:", err)
		permissions = []string{} // ✅ Changed from []dto.PermissionResponse{}
	}

	// Build response
	response := &dto.MenuResponse{
		ID:           menu.ID,
		UUID:         menu.UUID,
		Name:         menu.Name,
		Slug:         menu.Slug,
		Icon:         menu.Icon,
		ParentID:     menu.ParentID, // ✅ Keep as ParentID
		URL:          menu.URL,
		MenuOrder:    menu.MenuOrder,
		IsNavigation: menu.IsNavigation,
		UserType:     menu.UserType,
		Permissions:  permissions, // ✅ Now []string
		CreatedAt:    menu.CreatedAt,
		UpdatedAt:    menu.UpdatedAt,
	}

	return response, nil
}

func (s *menuService) UpdateMenu(request dto.UpdateMenuRequest, updatedBy int) (*dto.MenuResponse, error) {
	tx := database.CampMgmt.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// Get existing menu
	menu, err := s.menuRepo.GetMenuByUUID(request.UUID)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("menu not found")
	}

	// Check slug uniqueness (if changed)
	newSlug := strings.ToLower(strings.ReplaceAll(request.Slug, " ", "-"))
	if menu.Slug != newSlug {
		if _, err := s.menuRepo.GetMenuBySlug(newSlug); err == nil {
			tx.Rollback()
			return nil, fmt.Errorf("menu slug already exists")
		}
	}

	// Update menu fields
	menu.Name = request.Name
	menu.Slug = newSlug
	menu.Icon = request.Icon
	menu.ParentID = request.ParentID
	menu.URL = request.URL
	menu.MenuOrder = request.MenuOrder
	menu.IsNavigation = request.IsNavigation
	menu.UserType = request.UserType
	menu.UpdatedBy = updatedBy
	menu.UpdatedAt = time.Now()

	if err := s.menuRepo.UpdateMenu(tx, menu); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	return s.GetMenuByUUID(menu.UUID)
}

func (s *menuService) DeleteMenu(request dto.DeleteMenuRequest, deletedBy int) error {
	return s.menuRepo.DeleteMenu(request.UUID, deletedBy)
}
