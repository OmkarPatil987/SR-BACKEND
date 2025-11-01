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

type MenuRepository interface {
	CreateMenu(tx *gorm.DB, menu *model.Menu) error
	GetMenuByUUID(uuid string) (*model.Menu, error)
	GetMenuBySlug(slug string) (*model.Menu, error)
	GetMenuList(request dto.MenuListRequest) ([]dto.MenuResponse, int64, int64, error)
	GetMenuTree() ([]dto.MenuResponse, error)
	UpdateMenu(tx *gorm.DB, menu *model.Menu) error
	DeleteMenu(uuid string, deletedBy int) error
	GetMenuPermissions(menuID int) ([]string, error)
}

type menuRepository struct{}

func NewMenuRepository() MenuRepository {
	return &menuRepository{}
}

func (r *menuRepository) CreateMenu(tx *gorm.DB, menu *model.Menu) error {
	if err := tx.Create(menu).Error; err != nil {
		logrus.Error("Failed to create menu:", err)
		return fmt.Errorf("failed to create menu: %w", err)
	}
	return nil
}

func (r *menuRepository) GetMenuByUUID(uuid string) (*model.Menu, error) {
	var menu model.Menu
	if err := database.CampMgmt.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&menu).Error; err != nil {
		return nil, err
	}
	return &menu, nil
}

func (r *menuRepository) GetMenuBySlug(slug string) (*model.Menu, error) {
	var menu model.Menu
	if err := database.CampMgmt.Where("slug = ? AND deleted_at IS NULL", slug).First(&menu).Error; err != nil {
		return nil, err
	}
	return &menu, nil
}

func (r *menuRepository) GetMenuList(request dto.MenuListRequest) ([]dto.MenuResponse, int64, int64, error) {
	var menus []dto.MenuResponse
	var totalCount int64
	var filteredCount int64

	baseQuery := database.CampMgmt.Model(&model.Menu{}).Where("deleted_at IS NULL")
	if err := baseQuery.Count(&totalCount).Error; err != nil {
		return nil, 0, 0, err
	}

	filteredQuery := database.CampMgmt.
		Model(&model.Menu{}).
		Select(`
    id, uuid, name, slug, icon, parent_id as parent_id, 
    url, menu_order, is_navigation, user_type,
    created_at, updated_at
`).
		Where("deleted_at IS NULL")

	if request.Search != "" {
		searchTerm := "%" + strings.ToLower(request.Search) + "%"
		filteredQuery = filteredQuery.Where("LOWER(name) LIKE ? OR LOWER(slug) LIKE ?", searchTerm, searchTerm)
	}

	if request.ParentID != nil {
		filteredQuery = filteredQuery.Where("parent_id = ?", *request.ParentID)
	}

	if err := filteredQuery.Count(&filteredCount).Error; err != nil {
		return nil, 0, 0, err
	}

	sortBy := "menu_order"
	if request.SortBy != "" {
		sortBy = request.SortBy
	}
	sortOrder := "ASC"
	if strings.ToUpper(request.SortOrder) == "DESC" {
		sortOrder = "DESC"
	}
	filteredQuery = filteredQuery.Order(fmt.Sprintf("%s %s", sortBy, sortOrder))

	filteredQuery = filteredQuery.Offset(request.Offset).Limit(request.Limit)

	if err := filteredQuery.Find(&menus).Error; err != nil {
		return nil, 0, 0, err
	}

	for i, menu := range menus {
		permissions, err := r.GetMenuPermissions(menu.ID)
		if err != nil {
			logrus.Error("Failed to fetch menu permissions:", err)
			continue
		}
		menus[i].Permissions = permissions
	}

	return menus, totalCount, filteredCount, nil
}

func (r *menuRepository) GetMenuTree() ([]dto.MenuResponse, error) {
	// Step 1: Get ONLY root menus (parent_id = 0)
	var rootMenus []dto.MenuResponse

	err := database.CampMgmt.
		Model(&model.Menu{}).
		Select("id, uuid, name, slug, icon, parent_id, url, menu_order, is_navigation").
		Where("deleted_at IS NULL AND parent_id = 0").
		Order("menu_order ASC").
		Find(&rootMenus).Error

	if err != nil {
		logrus.Errorf("❌ Error fetching root menus: %v", err)
		return nil, err
	}

	logrus.Infof("📂 Found %d root menus", len(rootMenus))

	// Step 2: For each root menu, populate permissions and children
	for i := range rootMenus {
		logrus.Infof("Processing menu: %s (ID: %d)", rootMenus[i].Name, rootMenus[i].ID)

		// Get permissions
		permissions, err := r.GetMenuPermissions(rootMenus[i].ID)
		if err != nil {
			logrus.Errorf("❌ Error getting permissions for menu %d: %v", rootMenus[i].ID, err)
			rootMenus[i].Permissions = []string{}
		} else {
			rootMenus[i].Permissions = permissions
			logrus.Infof("✅ Menu '%s' has %d permissions: %v", rootMenus[i].Name, len(permissions), permissions)
		}

		// Get children recursively
		rootMenus[i].Children = r.getChildMenus(rootMenus[i].ID)
	}

	return rootMenus, nil
}

// Helper function to recursively get child menus
func (r *menuRepository) getChildMenus(parentID int) []dto.MenuResponse {
	var children []dto.MenuResponse

	err := database.CampMgmt.
		Model(&model.Menu{}).
		Select("id, uuid, name, slug, icon, parent_id, url, menu_order, is_navigation").
		Where("deleted_at IS NULL AND parent_id = ?", parentID).
		Order("menu_order ASC").
		Find(&children).Error

	if err != nil {
		logrus.Errorf("❌ Error fetching children for parent %d: %v", parentID, err)
		return nil
	}

	if len(children) == 0 {
		return nil // Return nil for empty to get omitempty behavior
	}

	// For each child, get permissions and their children
	for i := range children {
		// Get permissions for this child
		permissions, err := r.GetMenuPermissions(children[i].ID)
		if err != nil {
			logrus.Errorf("❌ Error getting permissions for child menu %d: %v", children[i].ID, err)
			children[i].Permissions = []string{}
		} else {
			children[i].Permissions = permissions
		}

		// Recursively get nested children
		children[i].Children = r.getChildMenus(children[i].ID)
	}

	return children
}

func (r *menuRepository) UpdateMenu(tx *gorm.DB, menu *model.Menu) error {
	if err := tx.Save(menu).Error; err != nil {
		logrus.Error("Failed to update menu:", err)
		return fmt.Errorf("failed to update menu: %w", err)
	}
	return nil
}

func (r *menuRepository) DeleteMenu(uuid string, deletedBy int) error {
	if err := database.CampMgmt.Model(&model.Menu{}).
		Where("uuid = ?", uuid).
		Updates(map[string]interface{}{
			"deleted_at": gorm.Expr("NOW()"),
			"updated_by": deletedBy,
		}).Error; err != nil {
		return fmt.Errorf("failed to delete menu: %w", err)
	}
	return nil
}

func (r *menuRepository) GetMenuPermissions(menuID int) ([]string, error) {
	var permissionSlugs []string

	err := database.CampMgmt.
		Model(&model.Permission{}).
		Select("slug").
		Where("menu_id = ? AND deleted_at IS NULL", menuID).
		Order("slug ASC").
		Pluck("slug", &permissionSlugs).Error

	if err != nil {
		logrus.Errorf("❌ Error fetching permissions for menu %d: %v", menuID, err)
		return []string{}, err
	}

	// Return empty array (not nil) if no permissions found
	if len(permissionSlugs) == 0 {
		logrus.Warnf("⚠️  No permissions found for menu ID %d", menuID)
		return []string{}, nil
	}

	logrus.Infof("✅ Menu %d permissions: %v", menuID, permissionSlugs)
	return permissionSlugs, nil
}
