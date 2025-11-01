package dto

// ==================== COMMON RESPONSES ====================

type SuccessResponse struct {
	Status     string      `json:"status"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data,omitempty"`
	StatusCode int         `json:"status_code"`
}

type ErrorResponse struct {
	Status     string      `json:"status"`
	Message    string      `json:"message"`
	Errors     interface{} `json:"errors,omitempty"`
	StatusCode int         `json:"status_code"`
}

type ListResponse struct {
	Status        string      `json:"status"`
	Message       string      `json:"message"`
	Data          interface{} `json:"data"`
	TotalCount    int64       `json:"total_count"`
	FilteredCount int64       `json:"filtered_count"`
	StatusCode    int         `json:"status_code"`
}

// ==================== PAGINATION ====================
type PaginationMeta struct {
	Limit         int   `json:"limit"`
	Offset        int   `json:"offset"`
	TotalCount    int64 `json:"total_count"`
	FilteredCount int64 `json:"filtered_count"`
	CurrentPage   int   `json:"current_page"`
	TotalPages    int   `json:"total_pages"`
}

// ==================== UUID REQUEST ====================
type UUIDRequest struct {
	UUID string `json:"uuid" validate:"required"`
}

// ==================== BULK DELETE ====================
type BulkDeleteRequest struct {
	UUIDs []string `json:"uuids" validate:"required,min=1"`
}

type BulkDeleteResponse struct {
	SuccessCount int      `json:"success_count"`
	FailedCount  int      `json:"failed_count"`
	FailedUUIDs  []string `json:"failed_uuids,omitempty"`
}

// ==================== USER TYPE ====================
type UserTypeResponse struct {
	ID       int    `json:"id"`
	UUID     string `json:"uuid"`
	UserType string `json:"user_type"`
	Label    string `json:"label"`
}

type GetUserTypesResponse struct {
	UserTypes []UserTypeResponse `json:"user_types"`
}
