package dto

import "time"

// Request DTOs
type CreateProductRequest struct {
	Name        string  `json:"name" validate:"required,min=2,max=255"`
	Description string  `json:"description" validate:"max=1000"`
	Price       float64 `json:"price" validate:"required,gt=0"`
	SKU         string  `json:"sku" validate:"required,min=3,max=50"`
	Category    string  `json:"category" validate:"max=100"`
	Stock       int     `json:"stock" validate:"gte=0"`
	QRData      string  `json:"qr_data"` // Data to encode in QR (optional)
}

type UpdateProductRequest struct {
	UUID        string  `json:"uuid" validate:"required"`
	Name        string  `json:"name" validate:"required,min=2,max=255"`
	Description string  `json:"description" validate:"max=1000"`
	Price       float64 `json:"price" validate:"required,gt=0"`
	SKU         string  `json:"sku" validate:"required,min=3,max=50"`
	Category    string  `json:"category" validate:"max=100"`
	Stock       int     `json:"stock" validate:"gte=0"`
	IsActive    bool    `json:"is_active"`
	QRData      string  `json:"qr_data"`
}

type ProductListRequest struct {
	Search   string  `json:"search"`
	Category string  `json:"category"`
	IsActive *bool   `json:"is_active"`
	MinPrice float64 `json:"min_price"`
	MaxPrice float64 `json:"max_price"`
	SortBy   string  `json:"sort_by"`  // name, price, created_at
	OrderBy  string  `json:"order_by"` // asc, desc
	Limit    int     `json:"limit"`
	Offset   int     `json:"offset"`
}

type DeleteProductRequest struct {
	UUID string `json:"uuid" validate:"required"`
}

type GenerateQRRequest struct {
	UUID string `json:"uuid" validate:"required"`
	Data string `json:"data"` // Custom data to encode (optional)
}

// Response DTOs
type ProductResponse struct {
	ID          int                    `json:"id"`
	UUID        string                 `json:"uuid"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Price       float64                `json:"price"`
	SKU         string                 `json:"sku"`
	Category    string                 `json:"category"`
	Stock       int                    `json:"stock"`
	IsActive    bool                   `json:"is_active"`
	QRCode      string                 `json:"qr_code"`
	QRData      string                 `json:"qr_data"`
	Images      []ProductImageResponse `json:"images"`
	CreatedBy   int                    `json:"created_by"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

type ProductImageResponse struct {
	ID        int    `json:"id"`
	UUID      string `json:"uuid"`
	ImagePath string `json:"image_path"`
	ImageName string `json:"image_name"`
	ImageSize int64  `json:"image_size"`
	IsMain    bool   `json:"is_main"`
}

type ProductListResponse struct {
	Products      []ProductResponse `json:"products"`
	TotalCount    int64             `json:"total_count"`
	FilteredCount int64             `json:"filtered_count"`
}
