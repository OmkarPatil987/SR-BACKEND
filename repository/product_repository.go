package repository

import (
	"cmrf-campmgmt-backend/database"
	"cmrf-campmgmt-backend/dto"
	"cmrf-campmgmt-backend/model"
	"errors"
	"fmt"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type ProductRepository interface {
	CreateProduct(product *model.Product) error
	GetProductByUUID(uuid string) (*model.Product, error)
	GetProductByID(id int) (*model.Product, error)
	GetProductBySKU(sku string) (*model.Product, error)
	UpdateProduct(product *model.Product) error
	DeleteProduct(uuid string, deletedBy int) error
	GetProductList(request dto.ProductListRequest) ([]dto.ProductResponse, int64, int64, error)

	// Image methods
	CreateProductImage(image *model.ProductImage) error
	GetProductImages(productID int) ([]model.ProductImage, error)
	DeleteProductImage(imageUUID string) error
	SetMainImage(productID int, imageID int) error

	// QR methods
	UpdateProductQR(uuid string, qrPath string, qrData string) error

	// Check methods
	IsSKUExists(sku string, excludeUUID string) (bool, error)
}

type productRepository struct{}

func NewProductRepository() ProductRepository {
	return &productRepository{}
}

func (r *productRepository) CreateProduct(product *model.Product) error {
	if err := database.CampMgmt.Create(product).Error; err != nil {
		logrus.Errorf("Error creating product: %v", err)
		return err
	}
	return nil
}

func (r *productRepository) GetProductByUUID(uuid string) (*model.Product, error) {
	var product model.Product

	err := database.CampMgmt.
		Preload("Images", "deleted_at IS NULL").
		Where("uuid = ? AND deleted_at IS NULL", uuid).
		First(&product).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		logrus.Errorf("Error fetching product: %v", err)
		return nil, err
	}

	return &product, nil
}

func (r *productRepository) GetProductByID(id int) (*model.Product, error) {
	var product model.Product

	err := database.CampMgmt.
		Preload("Images", "deleted_at IS NULL").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&product).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	return &product, nil
}

func (r *productRepository) GetProductBySKU(sku string) (*model.Product, error) {
	var product model.Product

	err := database.CampMgmt.
		Where("sku = ? AND deleted_at IS NULL", sku).
		First(&product).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	return &product, nil
}

func (r *productRepository) UpdateProduct(product *model.Product) error {
	if err := database.CampMgmt.Save(product).Error; err != nil {
		logrus.Errorf("Error updating product: %v", err)
		return err
	}
	return nil
}

func (r *productRepository) DeleteProduct(uuid string, deletedBy int) error {
	now := gorm.Expr("NOW()")

	result := database.CampMgmt.
		Model(&model.Product{}).
		Where("uuid = ? AND deleted_at IS NULL", uuid).
		Updates(map[string]interface{}{
			"deleted_at": now,
			"updated_by": deletedBy,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("product not found")
	}

	return nil
}

func (r *productRepository) GetProductList(request dto.ProductListRequest) ([]dto.ProductResponse, int64, int64, error) {
	var products []dto.ProductResponse
	var totalCount int64
	var filteredCount int64

	// Base query
	query := database.CampMgmt.
		Model(&model.Product{}).
		Where("deleted_at IS NULL")

	// Count total records
	if err := query.Count(&totalCount).Error; err != nil {
		return nil, 0, 0, err
	}

	// Apply filters
	if request.Search != "" {
		search := "%" + request.Search + "%"
		query = query.Where("name LIKE ? OR description LIKE ? OR sku LIKE ?", search, search, search)
	}

	if request.Category != "" {
		query = query.Where("category = ?", request.Category)
	}

	if request.IsActive != nil {
		query = query.Where("is_active = ?", *request.IsActive)
	}

	if request.MinPrice > 0 {
		query = query.Where("price >= ?", request.MinPrice)
	}

	if request.MaxPrice > 0 {
		query = query.Where("price <= ?", request.MaxPrice)
	}

	// Count filtered records
	if err := query.Count(&filteredCount).Error; err != nil {
		return nil, 0, 0, err
	}

	// Apply sorting
	sortBy := "created_at"
	if request.SortBy != "" {
		sortBy = request.SortBy
	}

	orderBy := "DESC"
	if request.OrderBy != "" {
		orderBy = request.OrderBy
	}

	query = query.Order(fmt.Sprintf("%s %s", sortBy, orderBy))

	// Apply pagination
	if request.Limit > 0 {
		query = query.Limit(request.Limit)
	}
	if request.Offset > 0 {
		query = query.Offset(request.Offset)
	}

	// Fetch with images
	var productModels []model.Product
	if err := query.Preload("Images", "deleted_at IS NULL").Find(&productModels).Error; err != nil {
		return nil, 0, 0, err
	}

	// Convert to response DTOs
	for _, product := range productModels {
		var images []dto.ProductImageResponse
		for _, img := range product.Images {
			images = append(images, dto.ProductImageResponse{
				ID:        img.ID,
				UUID:      img.UUID,
				ImagePath: img.ImagePath,
				ImageName: img.ImageName,
				ImageSize: img.ImageSize,
				IsMain:    img.IsMain,
			})
		}

		products = append(products, dto.ProductResponse{
			ID:          product.ID,
			UUID:        product.UUID,
			Name:        product.Name,
			Description: product.Description,
			Price:       product.Price,
			SKU:         product.SKU,
			Category:    product.Category,
			Stock:       product.Stock,
			IsActive:    product.IsActive,
			QRCode:      product.QRCode,
			QRData:      product.QRData,
			Images:      images,
			CreatedBy:   product.CreatedBy,
			CreatedAt:   product.CreatedAt,
			UpdatedAt:   product.UpdatedAt,
		})
	}

	return products, totalCount, filteredCount, nil
}

// Image methods
func (r *productRepository) CreateProductImage(image *model.ProductImage) error {
	return database.CampMgmt.Create(image).Error
}

func (r *productRepository) GetProductImages(productID int) ([]model.ProductImage, error) {
	var images []model.ProductImage
	err := database.CampMgmt.
		Where("product_id = ? AND deleted_at IS NULL", productID).
		Order("is_main DESC, created_at ASC").
		Find(&images).Error
	return images, err
}

func (r *productRepository) DeleteProductImage(imageUUID string) error {
	return database.CampMgmt.
		Model(&model.ProductImage{}).
		Where("uuid = ?", imageUUID).
		Update("deleted_at", gorm.Expr("NOW()")).Error
}

func (r *productRepository) SetMainImage(productID int, imageID int) error {
	tx := database.CampMgmt.Begin()

	// Remove main flag from all images
	if err := tx.Model(&model.ProductImage{}).
		Where("product_id = ?", productID).
		Update("is_main", false).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Set new main image
	if err := tx.Model(&model.ProductImage{}).
		Where("id = ?", imageID).
		Update("is_main", true).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (r *productRepository) UpdateProductQR(uuid string, qrPath string, qrData string) error {
	return database.CampMgmt.
		Model(&model.Product{}).
		Where("uuid = ?", uuid).
		Updates(map[string]interface{}{
			"qr_code": qrPath,
			"qr_data": qrData,
		}).Error
}

func (r *productRepository) IsSKUExists(sku string, excludeUUID string) (bool, error) {
	var count int64
	query := database.CampMgmt.
		Model(&model.Product{}).
		Where("sku = ? AND deleted_at IS NULL", sku)

	if excludeUUID != "" {
		query = query.Where("uuid != ?", excludeUUID)
	}

	err := query.Count(&count).Error
	return count > 0, err
}
