package dto

import "time"

// ==================== ROLE CREATE ====================
type CreateRoleRequest struct {
	Name     string `json:"name" validate:"required,min=3,max=200"`
	Slug     string `json:"slug" validate:"required,min=3,max=255"`
	UserType int    `json:"user_type" validate:"required"`
}

// ==================== ROLE UPDATE ====================
type UpdateRoleRequest struct {
	UUID     string `json:"uuid" validate:"required"`
	Name     string `json:"name" validate:"required,min=3,max=200"`
	Slug     string `json:"slug" validate:"required,min=3,max=255"`
	UserType int    `json:"user_type" validate:"required"`
}

// ==================== ROLE LIST ====================
type RoleListRequest struct {
	Limit     int    `json:"limit" validate:"required,min=1,max=100"`
	Offset    int    `json:"offset" validate:"min=0"`
	Search    string `json:"search"`
	UserType  int    `json:"user_type"`
	SortBy    string `json:"sort_by"`
	SortOrder string `json:"sort_order"`
}

// ==================== ROLE RESPONSE ====================
type RoleResponse struct {
	ID            int                      `json:"id"`
	UUID          string                   `json:"uuid"`
	Name          string                   `json:"name"`
	Slug          string                   `json:"slug"`
	UserType      int                      `json:"user_type"`
	UserTypeLabel string                   `json:"user_type_label"`
	Permissions   []RolePermissionResponse `json:"permissions"`
	CreatedBy     int                      `json:"created_by"`
	CreatedByName string                   `json:"created_by_name"`
	CreatedAt     time.Time                `json:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at"`
}

// ==================== ROLE BASIC (for user response) ====================
type RoleBasic struct {
	ID   int    `json:"id"`
	UUID string `json:"uuid"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// ==================== ASSIGN PERMISSIONS ====================
type AssignPermissionsRequest struct {
	RoleUUID    string                 `json:"role_uuid" validate:"required"`
	Permissions []AssignPermissionItem `json:"permissions" validate:"required,min=1"`
}

type AssignPermissionItem struct {
	MenuID        int   `json:"menu_id" validate:"required"`
	PermissionIDs []int `json:"permission_ids" validate:"required,min=1"`
}

// ==================== ROLE PERMISSION RESPONSE ====================
type RolePermissionResponse struct {
	MenuID         int      `json:"menu_id"`
	MenuName       string   `json:"menu_name"`
	MenuSlug       string   `json:"menu_slug"`
	PermissionIDs  []int    `json:"permission_ids"`
	PermissionList []string `json:"permission_list"`
}

// ==================== DELETE ROLE ====================
type DeleteRoleRequest struct {
	UUID string `json:"uuid" validate:"required"`
}

// ==================== GET ROLE DETAILS ====================
type GetRoleDetailsRequest struct {
	UUID string `json:"uuid" validate:"required"`
}

// ==================== GET ROLES BY USER TYPE ====================
type GetRolesByUserTypeRequest struct {
	UserType int `json:"user_type" validate:"required"`
}

type GetRolesByUserTypeResponse struct {
	Roles []RoleBasic `json:"roles"`
}
