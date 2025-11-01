package dto

import "time"

// ==================== USER CREATE ====================
type CreateUserRequest struct {
	Name     string `json:"name" validate:"required,min=3,max=200"`
	Email    string `json:"email" validate:"required,email"`
	Mobile   string `json:"mobile" validate:"required,min=10,max=20"`
	Password string `json:"password" validate:"required,min=8"`
	UserType int    `json:"user_type" validate:"required"`
	RoleIDs  []int  `json:"role_ids" validate:"required,min=1"`
}

// ==================== USER UPDATE ====================
type UpdateUserRequest struct {
	UUID     string `json:"uuid" validate:"required"`
	Name     string `json:"name" validate:"required,min=3,max=200"`
	Email    string `json:"email" validate:"required,email"`
	Mobile   string `json:"mobile" validate:"required,min=10,max=20"`
	UserType int    `json:"user_type" validate:"required"`
	RoleIDs  []int  `json:"role_ids" validate:"required,min=1"`
	IsActive *bool  `json:"is_active"`
}

// ==================== USER LIST ====================
type UserListRequest struct {
	Limit     int    `json:"limit" validate:"required,min=1,max=100"`
	Offset    int    `json:"offset" validate:"min=0"`
	Search    string `json:"search"`
	UserType  int    `json:"user_type"`
	IsActive  *bool  `json:"is_active"`
	SortBy    string `json:"sort_by"`
	SortOrder string `json:"sort_order"`
}

// ==================== USER RESPONSE ====================
type UserResponse struct {
	ID                int         `json:"id"`
	UUID              string      `json:"uuid"`
	Name              string      `json:"name"`
	Email             string      `json:"email"`
	Mobile            string      `json:"mobile"`
	UserType          string      `json:"user_type"`
	UserTypeLabel     string      `json:"user_type_label"`
	Roles             []RoleBasic `json:"roles"`
	IsActive          bool        `json:"is_active"`
	IsPasswordChanged bool        `json:"is_password_changed"`
	CreatedBy         int         `json:"created_by"`
	CreatedByName     string      `json:"created_by_name"`
	CreatedAt         time.Time   `json:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at"`
}

// ==================== LOGIN ====================
type LoginRequest struct {
	EmailOrMobile string `json:"username" validate:"required"`
	Password      string `json:"password" validate:"required"`
}

type LoginResponse struct {
	Token     string       `json:"Token"`
	User      UserResponse `json:"User"`
	ExpiresAt time.Time    `json:"ExpiresAt"`
	// Permissions []UserPermissionResponse `json:"permissions"`
	// Menus       []MenuResponse           `json:"menus"`
	// Roles       []RoleBasic              `json:"roles"`
}

// ==================== CHANGE PASSWORD ====================
type ChangePasswordRequest struct {
	UUID            string `json:"uuid" validate:"required"`
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8"`
}

// ==================== UPDATE STATUS ====================
type UpdateUserStatusRequest struct {
	UUID     string `json:"uuid" validate:"required"`
	IsActive bool   `json:"is_active"`
}

// ==================== DELETE USER ====================
type DeleteUserRequest struct {
	UUID string `json:"uuid" validate:"required"`
}

// ==================== USER DETAILS ====================
type GetUserDetailsRequest struct {
	UUID string `json:"uuid" validate:"required"`
}
