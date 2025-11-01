package controller

import (
	"cmrf-campmgmt-backend/dto"
	"cmrf-campmgmt-backend/service"
	"cmrf-campmgmt-backend/util"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type ProductController interface {
	CreateProduct(c *gin.Context)
	GetProduct(c *gin.Context)
	UpdateProduct(c *gin.Context)
	DeleteProduct(c *gin.Context)
	ProductList(c *gin.Context)

	// Image methods
	UploadImages(c *gin.Context)
	DeleteImage(c *gin.Context)
	SetMainImage(c *gin.Context)

	// QR methods
	GenerateQR(c *gin.Context)
}

type productController struct {
	productService service.ProductService
}

func NewProductController(productService service.ProductService) ProductController {
	return &productController{productService: productService}
}

func (ctrl *productController) CreateProduct(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("CreateProduct@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.CreateProductRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&request); err != nil {
		logrus.Error("Error decoding request body:", err)
		util.ValidationResponse(c, "Invalid request data")
		return
	}

	validationResp := util.ValidateRequest(c, request)
	if validationResp != nil {
		util.ValidationResponse(c, validationResp.(string))
		return
	}

	userId := c.GetHeader("auth_user_id")
	if userId == "" {
		util.UnauthorizedResponse(c, "Authorization failed: User ID is missing")
		return
	}

	authUserId, err := strconv.Atoi(userId)
	if err != nil {
		util.ValidationResponse(c, "Invalid user ID")
		return
	}

	product, err := ctrl.productService.CreateProduct(request, authUserId)
	if err != nil {
		logrus.Error("Error creating product:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Product created successfully", product)
}

func (ctrl *productController) GetProduct(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("GetProduct@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	uuid := c.Query("uuid")
	if uuid == "" {
		util.ValidationResponse(c, "UUID is required")
		return
	}

	product, err := ctrl.productService.GetProductByUUID(uuid)
	if err != nil {
		logrus.Error("Error fetching product:", err)
		util.NotFoundResponse(c, "Product not found")
		return
	}

	util.SuccessResponse(c, "Product fetched successfully", product)
}

func (ctrl *productController) UpdateProduct(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("UpdateProduct@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.UpdateProductRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&request); err != nil {
		logrus.Error("Error decoding request body:", err)
		util.ValidationResponse(c, "Invalid request data")
		return
	}

	validationResp := util.ValidateRequest(c, request)
	if validationResp != nil {
		util.ValidationResponse(c, validationResp.(string))
		return
	}

	userId := c.GetHeader("auth_user_id")
	authUserId, _ := strconv.Atoi(userId)

	product, err := ctrl.productService.UpdateProduct(request, authUserId)
	if err != nil {
		logrus.Error("Error updating product:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Product updated successfully", product)
}

func (ctrl *productController) DeleteProduct(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("DeleteProduct@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.DeleteProductRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&request); err != nil {
		logrus.Error("Error decoding request body:", err)
		util.ValidationResponse(c, "Invalid request data")
		return
	}

	validationResp := util.ValidateRequest(c, request)
	if validationResp != nil {
		util.ValidationResponse(c, validationResp.(string))
		return
	}

	userId := c.GetHeader("auth_user_id")
	authUserId, _ := strconv.Atoi(userId)

	err := ctrl.productService.DeleteProduct(request, authUserId)
	if err != nil {
		logrus.Error("Error deleting product:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Product deleted successfully", nil)
}

func (ctrl *productController) ProductList(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("ProductList@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.ProductListRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&request); err != nil {
		logrus.Error("Error decoding request body:", err)
		util.ValidationResponse(c, "Invalid request data")
		return
	}

	products, err := ctrl.productService.GetProductList(request)
	if err != nil {
		logrus.Error("Error fetching product list:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.ListResponse(c, "Products fetched successfully",
		products.Products, products.TotalCount, products.FilteredCount)
}

// Image methods
func (ctrl *productController) UploadImages(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("UploadImages@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	productUUID := c.PostForm("product_uuid")
	if productUUID == "" {
		util.ValidationResponse(c, "Product UUID is required")
		return
	}

	form, err := c.MultipartForm()
	if err != nil {
		util.ValidationResponse(c, "Invalid multipart form")
		return
	}

	files := form.File["images"]
	if len(files) == 0 {
		util.ValidationResponse(c, "No images provided")
		return
	}

	if len(files) > 10 {
		util.ValidationResponse(c, "Maximum 10 images allowed")
		return
	}

	err = ctrl.productService.UploadProductImages(productUUID, files)
	if err != nil {
		logrus.Error("Error uploading images:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Images uploaded successfully", nil)
}

func (ctrl *productController) DeleteImage(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("DeleteImage@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	imageUUID := c.Query("image_uuid")
	if imageUUID == "" {
		util.ValidationResponse(c, "Image UUID is required")
		return
	}

	err := ctrl.productService.DeleteProductImage(imageUUID)
	if err != nil {
		logrus.Error("Error deleting image:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Image deleted successfully", nil)
}

func (ctrl *productController) SetMainImage(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("SetMainImage@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	productUUID := c.PostForm("product_uuid")
	imageUUID := c.PostForm("image_uuid")

	if productUUID == "" || imageUUID == "" {
		util.ValidationResponse(c, "Product UUID and Image UUID are required")
		return
	}

	err := ctrl.productService.SetMainImage(productUUID, imageUUID)
	if err != nil {
		logrus.Error("Error setting main image:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Main image set successfully", nil)
}

// QR methods
func (ctrl *productController) GenerateQR(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("GenerateQR@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.GenerateQRRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&request); err != nil {
		logrus.Error("Error decoding request body:", err)
		util.ValidationResponse(c, "Invalid request data")
		return
	}

	validationResp := util.ValidateRequest(c, request)
	if validationResp != nil {
		util.ValidationResponse(c, validationResp.(string))
		return
	}

	product, err := ctrl.productService.GenerateQRCode(request)
	if err != nil {
		logrus.Error("Error generating QR code:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "QR code generated successfully", product)
}
