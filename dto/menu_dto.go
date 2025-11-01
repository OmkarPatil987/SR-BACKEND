package dto

import "time"

// ==================== MENU CREATE ====================
type CreateMenuRequest struct {
	Name         string `json:"name" validate:"required,min=3,max=100"`
	Slug         string `json:"slug" validate:"required,min=3,max=150"`
	Icon         string `json:"icon"`
	ParentID     int    `json:"parent_id"`
	URL          string `json:"url"`
	MenuOrder    int    `json:"menu_order"`
	IsNavigation int    `json:"is_navigation"`
	UserType     string `json:"user_type"`
}

// ==================== MENU UPDATE ====================
type UpdateMenuRequest struct {
	UUID         string `json:"uuid" validate:"required"`
	Name         string `json:"name" validate:"required,min=3,max=100"`
	Slug         string `json:"slug" validate:"required,min=3,max=150"`
	Icon         string `json:"icon"`
	ParentID     int    `json:"parent_id"`
	URL          string `json:"url"`
	MenuOrder    int    `json:"menu_order"`
	IsNavigation int    `json:"is_navigation"`
	UserType     string `json:"user_type"`
}

// ==================== MENU LIST ====================
type MenuListRequest struct {
	Limit     int    `json:"limit" validate:"required,min=1,max=100"`
	Offset    int    `json:"offset" validate:"min=0"`
	Search    string `json:"search"`
	ParentID  *int   `json:"parent_id"`
	SortBy    string `json:"sort_by"`
	SortOrder string `json:"sort_order"`
}

// ==================== MENU RESPONSE ====================
type MenuResponse struct {
	ID           int               `json:"id"`
	UUID         string            `json:"uuid,omitempty"`
	Name         string            `json:"name"`
	Slug         string            `json:"slug"`
	Icon         string            `json:"icon"`
	ParentID     int               `json:"parent_id"`
	URL          string            `json:"url"`
	MenuOrder    int               `json:"menu_order"`
	IsNavigation int               `json:"is_navigation"`
	UserType     string            `json:"user_type,omitempty"`
	Permissions  []string          `json:"permissions"`        // ✅ Must be []string
	Children     []MenuResponse    `json:"children,omitempty"` // ✅ Must be []MenuResponse
	CreatedAt    time.Time         `json:"created_at,omitempty"`
	UpdatedAt    time.Time         `json:"updated_at,omitempty"`
	SubMenus     []SubMenuResponse `json:"sub_menus,omitempty"`
}

type SubMenuResponse struct {
	ID           int               `json:"id"`
	UUID         string            `json:"uuid,omitempty"`
	Name         string            `json:"name"`
	Slug         string            `json:"slug"`
	Icon         string            `json:"icon"`
	URL          string            `json:"url"`
	MenuOrder    int               `json:"menu_order"`
	IsNavigation int               `json:"is_navigation"`
	Permissions  []string          `json:"permissions"`
	SubMenus     []SubMenuResponse `json:"sub_menus,omitempty"`
}

// ==================== DELETE MENU ====================
type DeleteMenuRequest struct {
	UUID string `json:"uuid" validate:"required"`
}

// ==================== GET MENU DETAILS ====================
type GetMenuDetailsRequest struct {
	UUID string `json:"uuid" validate:"required"`
}

// ==================== GET MENU TREE ====================
type GetMenuTreeRequest struct {
	UserType int `json:"user_type"`
}
