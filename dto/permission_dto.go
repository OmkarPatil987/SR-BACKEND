package dto

import "time"

// ==================== PERMISSION CREATE ====================
type CreatePermissionRequest struct {
	MenuID         int    `json:"menu_id" validate:"required"`
	PermissionName string `json:"permission_name" validate:"required,min=3,max=100"`
	Slug           string `json:"slug" validate:"required,min=3,max=150"`
}

// ==================== PERMISSION UPDATE ====================
type UpdatePermissionRequest struct {
	UUID           string `json:"uuid" validate:"required"`
	MenuID         int    `json:"menu_id" validate:"required"`
	PermissionName string `json:"permission_name" validate:"required,min=3,max=100"`
	Slug           string `json:"slug" validate:"required,min=3,max=150"`
}

// ==================== PERMISSION LIST ====================
type PermissionListRequest struct {
	Limit     int    `json:"limit" validate:"required,min=1,max=100"`
	Offset    int    `json:"offset" validate:"min=0"`
	MenuID    int    `json:"menu_id"`
	Search    string `json:"search"`
	SortBy    string `json:"sort_by"`
	SortOrder string `json:"sort_order"`
}

// ==================== PERMISSION RESPONSE ====================
type PermissionResponse struct {
	ID             int       `json:"id"`
	UUID           string    `json:"uuid"`
	MenuID         int       `json:"menu_id"`
	MenuName       string    `json:"menu_name"`
	PermissionName string    `json:"permission_name"`
	Slug           string    `json:"slug"`
	CreatedAt      time.Time `json:"created_at"`
}

// ==================== USER PERMISSION RESPONSE (for login) ====================
type UserPermissionResponse struct {
	MenuSlug       string `json:"menu_slug"`
	PermissionSlug string `json:"permission_slug"`
}

// ==================== DELETE PERMISSION ====================
type DeletePermissionRequest struct {
	UUID string `json:"uuid" validate:"required"`
}

// ==================== GET PERMISSION DETAILS ====================
type GetPermissionDetailsRequest struct {
	UUID string `json:"uuid" validate:"required"`
}

// ==================== GET PERMISSIONS BY MENU ====================
type GetPermissionsByMenuRequest struct {
	MenuID int `json:"menu_id" validate:"required"`
}

type GetPermissionsByMenuResponse struct {
	Permissions []PermissionResponse `json:"permissions"`
}

// ==================== BULK CREATE PERMISSIONS ====================
type BulkCreatePermissionsRequest struct {
	MenuID      int      `json:"menu_id" validate:"required"`
	Permissions []string `json:"permissions" validate:"required,min=1"`
}

type BulkPermissionItem struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}
