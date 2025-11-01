package service

import (
	"bytes"
	"cmrf-campmgmt-backend/dto"
	"cmrf-campmgmt-backend/model"
	"cmrf-campmgmt-backend/repository"
	"errors"
	"fmt"
	"image/png"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/skip2/go-qrcode"
)

type ProductService interface {
	CreateProduct(request dto.CreateProductRequest, createdBy int) (*dto.ProductResponse, error)
	GetProductByUUID(uuid string) (*dto.ProductResponse, error)
	UpdateProduct(request dto.UpdateProductRequest, updatedBy int) (*dto.ProductResponse, error)
	DeleteProduct(request dto.DeleteProductRequest, deletedBy int) error
	GetProductList(request dto.ProductListRequest) (*dto.ProductListResponse, error)

	// Image methods
	UploadProductImages(productUUID string, files []*multipart.FileHeader) error
	DeleteProductImage(imageUUID string) error
	SetMainImage(productUUID string, imageUUID string) error

	// QR methods
	GenerateQRCode(request dto.GenerateQRRequest) (*dto.ProductResponse, error)
}

type productService struct {
	productRepo repository.ProductRepository
}

func NewProductService(productRepo repository.ProductRepository) ProductService {
	return &productService{
		productRepo: productRepo,
	}
}

func (s *productService) CreateProduct(request dto.CreateProductRequest, createdBy int) (*dto.ProductResponse, error) {
	// Check if SKU already exists
	exists, err := s.productRepo.IsSKUExists(request.SKU, "")
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("SKU already exists")
	}

	// Create product
	product := &model.Product{
		UUID:        uuid.New().String(),
		Name:        request.Name,
		Description: request.Description,
		Price:       request.Price,
		SKU:         request.SKU,
		Category:    request.Category,
		Stock:       request.Stock,
		IsActive:    true,
		CreatedBy:   createdBy,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Generate QR code if data provided
	if request.QRData != "" {
		qrPath, err := s.generateQRCodeFile(product.UUID, request.QRData)
		if err != nil {
			logrus.Warnf("Failed to generate QR code: %v", err)
		} else {
			product.QRCode = qrPath
			product.QRData = request.QRData
		}
	}

	if err := s.productRepo.CreateProduct(product); err != nil {
		return nil, err
	}

	return s.GetProductByUUID(product.UUID)
}

func (s *productService) GetProductByUUID(uuid string) (*dto.ProductResponse, error) {
	product, err := s.productRepo.GetProductByUUID(uuid)
	if err != nil {
		return nil, err
	}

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

	return &dto.ProductResponse{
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
	}, nil
}

func (s *productService) UpdateProduct(request dto.UpdateProductRequest, updatedBy int) (*dto.ProductResponse, error) {
	product, err := s.productRepo.GetProductByUUID(request.UUID)
	if err != nil {
		return nil, err
	}

	// Check SKU uniqueness (excluding current product)
	if product.SKU != request.SKU {
		exists, err := s.productRepo.IsSKUExists(request.SKU, request.UUID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("SKU already exists")
		}
	}

	// Update product fields
	product.Name = request.Name
	product.Description = request.Description
	product.Price = request.Price
	product.SKU = request.SKU
	product.Category = request.Category
	product.Stock = request.Stock
	product.IsActive = request.IsActive
	product.UpdatedBy = updatedBy
	product.UpdatedAt = time.Now()

	// Update QR code if data changed
	if request.QRData != "" && product.QRData != request.QRData {
		qrPath, err := s.generateQRCodeFile(product.UUID, request.QRData)
		if err != nil {
			logrus.Warnf("Failed to update QR code: %v", err)
		} else {
			product.QRCode = qrPath
			product.QRData = request.QRData
		}
	}

	if err := s.productRepo.UpdateProduct(product); err != nil {
		return nil, err
	}

	return s.GetProductByUUID(product.UUID)
}

func (s *productService) DeleteProduct(request dto.DeleteProductRequest, deletedBy int) error {
	return s.productRepo.DeleteProduct(request.UUID, deletedBy)
}

func (s *productService) GetProductList(request dto.ProductListRequest) (*dto.ProductListResponse, error) {
	products, totalCount, filteredCount, err := s.productRepo.GetProductList(request)
	if err != nil {
		return nil, err
	}

	return &dto.ProductListResponse{
		Products:      products,
		TotalCount:    totalCount,
		FilteredCount: filteredCount,
	}, nil
}

// Image methods
func (s *productService) UploadProductImages(productUUID string, files []*multipart.FileHeader) error {
	product, err := s.productRepo.GetProductByUUID(productUUID)
	if err != nil {
		return err
	}

	uploadDir := "uploads/products/" + productUUID
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return fmt.Errorf("failed to create upload directory: %v", err)
	}

	for i, fileHeader := range files {
		// Validate file
		if !isValidImageFile(fileHeader.Filename) {
			continue
		}

		file, err := fileHeader.Open()
		if err != nil {
			logrus.Errorf("Failed to open file %s: %v", fileHeader.Filename, err)
			continue
		}
		defer file.Close()

		// Generate unique filename
		ext := filepath.Ext(fileHeader.Filename)
		filename := uuid.New().String() + ext
		filePath := filepath.Join(uploadDir, filename)

		// Save file
		dst, err := os.Create(filePath)
		if err != nil {
			logrus.Errorf("Failed to create file %s: %v", filePath, err)
			continue
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			logrus.Errorf("Failed to save file %s: %v", filePath, err)
			continue
		}

		// Save to database
		productImage := &model.ProductImage{
			ProductID: product.ID,
			UUID:      uuid.New().String(),
			ImagePath: filePath,
			ImageName: fileHeader.Filename,
			ImageSize: fileHeader.Size,
			IsMain:    i == 0, // First image as main
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if err := s.productRepo.CreateProductImage(productImage); err != nil {
			logrus.Errorf("Failed to save image record: %v", err)
		}
	}

	return nil
}

func (s *productService) DeleteProductImage(imageUUID string) error {
	return s.productRepo.DeleteProductImage(imageUUID)
}

func (s *productService) SetMainImage(productUUID string, imageUUID string) error {
	product, err := s.productRepo.GetProductByUUID(productUUID)
	if err != nil {
		return err
	}

	// Find the image
	var targetImageID int
	for _, img := range product.Images {
		if img.UUID == imageUUID {
			targetImageID = img.ID
			break
		}
	}

	if targetImageID == 0 {
		return errors.New("image not found")
	}

	return s.productRepo.SetMainImage(product.ID, targetImageID)
}

// QR methods
func (s *productService) GenerateQRCode(request dto.GenerateQRRequest) (*dto.ProductResponse, error) {
	product, err := s.productRepo.GetProductByUUID(request.UUID)
	if err != nil {
		return nil, err
	}

	qrData := request.Data
	if qrData == "" {
		qrData = fmt.Sprintf("Product: %s\nSKU: %s\nPrice: %.2f", product.Name, product.SKU, product.Price)
	}

	qrPath, err := s.generateQRCodeFile(product.UUID, qrData)
	if err != nil {
		return nil, err
	}

	if err := s.productRepo.UpdateProductQR(product.UUID, qrPath, qrData); err != nil {
		return nil, err
	}

	return s.GetProductByUUID(product.UUID)
}

// Helper methods
func (s *productService) generateQRCodeFile(productUUID string, data string) (string, error) {
	// Create QR code directory
	qrDir := "uploads/qrcodes"
	if err := os.MkdirAll(qrDir, 0755); err != nil {
		return "", err
	}

	// Generate QR code
	qrCode, err := qrcode.New(data, qrcode.Medium)
	if err != nil {
		return "", err
	}

	// Create file path
	filename := fmt.Sprintf("qr_%s.png", productUUID)
	filePath := filepath.Join(qrDir, filename)

	// Save QR code as PNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, qrCode.Image(256)); err != nil {
		return "", err
	}

	if err := os.WriteFile(filePath, buf.Bytes(), 0644); err != nil {
		return "", err
	}

	return filePath, nil
}

func isValidImageFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	validExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}

	for _, validExt := range validExtensions {
		if ext == validExt {
			return true
		}
	}
	return false
}
