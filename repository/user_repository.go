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

type UserRepository interface {
	CreateUser(tx *gorm.DB, user *model.User) error
	AssignRolesToUser(tx *gorm.DB, userID int, roleIDs []int, createdBy int) error
	GetUserByUUID(uuid string) (*model.User, error)
	GetUserByEmail(email string) (*model.User, error)
	GetUserByMobile(mobile string) (*model.User, error)
	GetUserByEmailOrMobile(emailOrMobile string) (*model.User, error)
	GetUserList(request dto.UserListRequest) ([]dto.UserResponse, int64, int64, error)
	UpdateUser(tx *gorm.DB, user *model.User) error
	UpdateUserStatus(uuid string, isActive bool) error
	DeleteUser(uuid string, deletedBy int) error
	GetUserRoles(userID int) ([]dto.RoleBasic, error)
	GetUserPermissions(userID int) ([]dto.UserPermissionResponse, error)
	GetUserMenus(userID int) ([]dto.MenuResponse, error)
	GetUserDetailsByUUID(uuid string) (*dto.UserResponse, error)
}

type userRepository struct{}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) CreateUser(tx *gorm.DB, user *model.User) error {
	if err := tx.Create(user).Error; err != nil {
		logrus.Error("Failed to create user:", err)
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

func (r *userRepository) AssignRolesToUser(tx *gorm.DB, userID int, roleIDs []int, createdBy int) error {
	// Delete existing roles
	if err := tx.Where("user_id = ?", userID).Delete(&model.UserRole{}).Error; err != nil {
		return fmt.Errorf("failed to delete existing roles: %w", err)
	}

	// Assign new roles
	for _, roleID := range roleIDs {
		userRole := model.UserRole{
			UserID:    userID,
			RoleID:    roleID,
			CreatedBy: createdBy,
		}
		if err := tx.Create(&userRole).Error; err != nil {
			return fmt.Errorf("failed to assign role: %w", err)
		}
	}
	return nil
}

func (r *userRepository) GetUserByUUID(uuid string) (*model.User, error) {
	var user model.User
	if err := database.CampMgmt.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	if err := database.CampMgmt.Where("email = ? AND deleted_at IS NULL", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetUserByMobile(mobile string) (*model.User, error) {
	var user model.User
	if err := database.CampMgmt.Where("mobile = ? AND deleted_at IS NULL", mobile).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetUserByEmailOrMobile(emailOrMobile string) (*model.User, error) {
	var user model.User
	if err := database.CampMgmt.Where("(email = ? OR mobile = ?) AND deleted_at IS NULL", emailOrMobile, emailOrMobile).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetUserList(request dto.UserListRequest) ([]dto.UserResponse, int64, int64, error) {
	var users []dto.UserResponse
	var totalCount int64
	var filteredCount int64

	// Base query for total count
	baseQuery := database.CampMgmt.Model(&model.User{}).Where("deleted_at IS NULL")
	if err := baseQuery.Count(&totalCount).Error; err != nil {
		return nil, 0, 0, err
	}

	// Filtered query
	filteredQuery := database.CampMgmt.
		Model(&model.User{}).
		Select(`
            users.id,
            users.uuid,
            users.name,
            users.email,
            users.mobile,
            users.user_type,
            users.is_active,
            users.is_password_changed,
            users.created_by,
            users.created_at,
            users.updated_at,
            utm.label AS user_type_label,
            creator.name AS created_by_name
        `).
		Joins("LEFT JOIN user_type_master utm ON utm.id = users.user_type").
		Joins("LEFT JOIN users creator ON creator.id = users.created_by").
		Where("users.deleted_at IS NULL")

	// Apply filters
	if request.Search != "" {
		searchTerm := "%" + strings.ToLower(request.Search) + "%"
		filteredQuery = filteredQuery.Where(
			"LOWER(users.name) LIKE ? OR LOWER(users.email) LIKE ? OR LOWER(users.mobile) LIKE ?",
			searchTerm, searchTerm, searchTerm,
		)
	}

	if request.UserType > 0 {
		filteredQuery = filteredQuery.Where("users.user_type = ?", request.UserType)
	}

	if request.IsActive != nil {
		filteredQuery = filteredQuery.Where("users.is_active = ?", *request.IsActive)
	}

	// Get filtered count
	if err := filteredQuery.Count(&filteredCount).Error; err != nil {
		return nil, 0, 0, err
	}

	// Apply sorting
	sortBy := "users.created_at"
	if request.SortBy != "" {
		sortBy = "users." + request.SortBy
	}
	sortOrder := "DESC"
	if strings.ToUpper(request.SortOrder) == "ASC" {
		sortOrder = "ASC"
	}
	filteredQuery = filteredQuery.Order(fmt.Sprintf("%s %s", sortBy, sortOrder))

	// Apply pagination
	filteredQuery = filteredQuery.Offset(request.Offset).Limit(request.Limit)

	// Execute query
	if err := filteredQuery.Find(&users).Error; err != nil {
		return nil, 0, 0, err
	}

	// Fetch roles for each user
	for i, user := range users {
		roles, err := r.GetUserRoles(user.ID)
		if err != nil {
			logrus.Error("Failed to fetch user roles:", err)
			continue
		}
		users[i].Roles = roles
	}

	return users, totalCount, filteredCount, nil
}

func (r *userRepository) UpdateUser(tx *gorm.DB, user *model.User) error {
	if err := tx.Save(user).Error; err != nil {
		logrus.Error("Failed to update user:", err)
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

func (r *userRepository) UpdateUserStatus(uuid string, isActive bool) error {
	if err := database.CampMgmt.Model(&model.User{}).Where("uuid = ?", uuid).Update("is_active", isActive).Error; err != nil {
		return fmt.Errorf("failed to update user status: %w", err)
	}
	return nil
}

func (r *userRepository) DeleteUser(uuid string, deletedBy int) error {
	if err := database.CampMgmt.Model(&model.User{}).
		Where("uuid = ?", uuid).
		Updates(map[string]interface{}{
			"deleted_at": gorm.Expr("NOW()"),
			"updated_by": deletedBy,
		}).Error; err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

func (r *userRepository) GetUserRoles(userID int) ([]dto.RoleBasic, error) {
	var roles []dto.RoleBasic
	err := database.CampMgmt.
		Model(&model.Role{}).
		Select("roles.id, roles.uuid, roles.name, roles.slug").
		Joins("INNER JOIN user_roles ON user_roles.role_id = roles.id").
		Where("user_roles.user_id = ? AND roles.deleted_at IS NULL", userID).
		Find(&roles).Error

	if err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *userRepository) GetUserPermissions(userID int) ([]dto.UserPermissionResponse, error) {
	var permissions []dto.UserPermissionResponse
	err := database.CampMgmt.Raw(`
        SELECT DISTINCT 
            m.slug AS menu_slug,
            p.slug AS permission_slug
        FROM user_roles ur
        INNER JOIN role_permissions rp ON rp.role_id = ur.role_id
        INNER JOIN menus m ON m.id = rp.menu_id
        INNER JOIN permissions p ON p.id = rp.permission_id
        WHERE ur.user_id = ? 
        AND m.deleted_at IS NULL 
        AND p.deleted_at IS NULL
        AND rp.deleted_at IS NULL
    `, userID).Scan(&permissions).Error

	if err != nil {
		return nil, err
	}
	return permissions, nil
}

func (r *userRepository) GetUserMenus(userID int) ([]dto.MenuResponse, error) {
	var menus []dto.MenuResponse

	// Get only ROOT menus (parent_id = 0)
	err := database.CampMgmt.Raw(`
        SELECT DISTINCT 
            m.id,
            m.uuid,
            m.name,
            m.slug,
            m.icon,
            m.parent_id,
            m.url,
            m.menu_order,
            m.is_navigation
        FROM user_roles ur
        INNER JOIN role_permissions rp ON rp.role_id = ur.role_id
        INNER JOIN menus m ON m.id = rp.menu_id
        WHERE ur.user_id = ? 
        AND m.parent_id = 0
        AND m.deleted_at IS NULL
        ORDER BY m.menu_order ASC
    `, userID).Scan(&menus).Error

	if err != nil {
		return nil, err
	}

	// ⚠️ THIS IS THE CRITICAL PART - Populate permissions for each menu
	for i := range menus {
		permissions, err := r.getMenuPermissionSlugs(userID, menus[i].ID)
		if err != nil {
			logrus.Error("Failed to fetch menu permissions:", err)
			menus[i].Permissions = []string{} // Empty array, not nil
		} else {
			menus[i].Permissions = permissions
		}

		// Get sub-menus
		menus[i].SubMenus = r.getSubMenus(userID, menus[i].ID)
	}

	return menus, nil
}

// Helper: Get permission slugs for a specific menu
func (r *userRepository) getMenuPermissionSlugs(userID int, menuID int) ([]string, error) {
	var slugs []string

	err := database.CampMgmt.Raw(`
        SELECT DISTINCT p.slug
        FROM permissions p
        INNER JOIN role_permissions rp ON rp.permission_id = p.id
        INNER JOIN user_roles ur ON ur.role_id = rp.role_id
        WHERE ur.user_id = ?
        AND p.menu_id = ?
        AND p.deleted_at IS NULL
        ORDER BY p.slug
    `, userID, menuID).Pluck("slug", &slugs).Error

	if err != nil {
		return []string{}, err
	}

	return slugs, nil
}

// Helper: Get sub-menus recursively
func (r *userRepository) getSubMenus(userID int, parentID int) []dto.SubMenuResponse {
	var subMenus []dto.SubMenuResponse

	database.CampMgmt.Raw(`
        SELECT DISTINCT 
            m.id,
            m.uuid,
            m.name,
            m.slug,
            m.icon,
            m.url,
            m.menu_order,
            m.is_navigation
        FROM user_roles ur
        INNER JOIN role_permissions rp ON rp.role_id = ur.role_id
        INNER JOIN menus m ON m.id = rp.menu_id
        WHERE ur.user_id = ? 
        AND m.parent_id = ?
        AND m.deleted_at IS NULL
        ORDER BY m.menu_order ASC
    `, userID, parentID).Scan(&subMenus)

	// Get permissions for each sub-menu
	for i := range subMenus {
		permissions, _ := r.getMenuPermissionSlugs(userID, subMenus[i].ID)
		subMenus[i].Permissions = permissions
		subMenus[i].SubMenus = r.getSubMenus(userID, subMenus[i].ID)
	}

	if len(subMenus) == 0 {
		return nil
	}

	return subMenus
}

func (r *userRepository) GetUserDetailsByUUID(uuid string) (*dto.UserResponse, error) {
	var userResponse dto.UserResponse

	err := database.CampMgmt.
		Model(&model.User{}).
		Select(`
            users.id,
            users.uuid,
            users.name,
            users.email,
            users.mobile,
            COALESCE(utm.label, '') AS user_type,
            COALESCE(utm.label, '') AS user_type_label,
            users.is_active,
            users.is_password_changed,
            users.created_by,
            COALESCE(creator.name, '') AS created_by_name,
            users.created_at,
            users.updated_at
        `).
		Joins("LEFT JOIN user_type_master utm ON utm.id = users.user_type").
		Joins("LEFT JOIN users creator ON creator.id = users.created_by").
		Where("users.uuid = ? AND users.deleted_at IS NULL", uuid).
		First(&userResponse).Error

	if err != nil {
		return nil, err
	}

	return &userResponse, nil
}
