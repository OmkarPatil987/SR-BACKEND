package model

import (
	"time"
)

type Product struct {
	ID          int        `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID        string     `gorm:"column:uuid;unique;not null" json:"uuid"`
	Name        string     `gorm:"column:name;not null" json:"name"`
	Description string     `gorm:"column:description;type:text" json:"description"`
	Price       float64    `gorm:"column:price;not null" json:"price"`
	SKU         string     `gorm:"column:sku;unique;not null" json:"sku"`
	Category    string     `gorm:"column:category" json:"category"`
	Stock       int        `gorm:"column:stock;default:0" json:"stock"`
	IsActive    bool       `gorm:"column:is_active;default:true" json:"is_active"`
	QRCode      string     `gorm:"column:qr_code" json:"qr_code"` // QR code image path
	QRData      string     `gorm:"column:qr_data" json:"qr_data"` // Data encoded in QR
	CreatedBy   int        `gorm:"column:created_by" json:"created_by"`
	UpdatedBy   int        `gorm:"column:updated_by" json:"updated_by"`
	CreatedAt   time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt   *time.Time `gorm:"column:deleted_at" json:"deleted_at"`

	// Relationships
	Images []ProductImage `gorm:"foreignKey:ProductID" json:"images,omitempty"`
}

type ProductImage struct {
	ID        int        `gorm:"primaryKey;autoIncrement" json:"id"`
	ProductID int        `gorm:"column:product_id;not null" json:"product_id"`
	UUID      string     `gorm:"column:uuid;unique;not null" json:"uuid"`
	ImagePath string     `gorm:"column:image_path;not null" json:"image_path"`
	ImageName string     `gorm:"column:image_name" json:"image_name"`
	ImageSize int64      `gorm:"column:image_size" json:"image_size"`
	IsMain    bool       `gorm:"column:is_main;default:false" json:"is_main"`
	CreatedAt time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at" json:"deleted_at"`
}

func (Product) TableName() string {
	return "products"
}

func (ProductImage) TableName() string {
	return "product_images"
}
