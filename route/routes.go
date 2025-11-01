package route

import (
	"cmrf-campmgmt-backend/app"
	"cmrf-campmgmt-backend/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// SetupRouter configures all routes
func SetupRouter(application *app.App) *gin.Engine {
	logrus.Info("Setting up router...")

	// Create Gin router
	router := gin.Default()

	// CORS Configuration
	router.Use(cors.New(cors.Config{
		AllowMethods:     []string{"GET", "POST", "OPTIONS", "PUT", "PATCH", "DELETE"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		AllowAllOrigins:  false,
		AllowOriginFunc:  func(origin string) bool { return true },
		MaxAge:           86400,
	}))

	// Global Middlewares
	router.Use(middleware.RequestLoggerMiddleware())

	// Health Check
	router.GET("/health-check", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "message": "CMRF Camp Management API is running"})
	})

	// Public Routes (No authentication required)
	logrus.Info("Registering public routes...")
	publicRoutes := router.Group("/api")
	{
		publicRoutes.POST("/login", application.UserController.Login)
	}
	logrus.Info("✅ Login route registered at POST /api/login")

	// Protected Routes - Users
	users := router.Group("/api/users")
	users.Use(middleware.TokenAuthentication())
	{
		users.POST("/create", application.UserController.CreateUser)
		users.POST("/list", application.UserController.UserList)
		users.GET("/details", application.UserController.UserDetails)
		users.POST("/update", application.UserController.UpdateUser)
		users.POST("/update-status", application.UserController.UpdateUserStatus)
		users.POST("/change-password", application.UserController.ChangePassword)
		users.POST("/delete", application.UserController.DeleteUser)
	}

	// Protected Routes - Roles
	roles := router.Group("/api/roles")
	roles.Use(middleware.TokenAuthentication())
	{
		roles.POST("/create", application.RoleController.CreateRole)
		roles.POST("/list", application.RoleController.RoleList)
		roles.GET("/details", application.RoleController.RoleDetails)
		roles.GET("/by-user-type", application.RoleController.GetRolesByUserType)
		roles.POST("/update", application.RoleController.UpdateRole)
		roles.POST("/delete", application.RoleController.DeleteRole)
		roles.POST("/assign-permissions", application.RoleController.AssignPermissions)
	}

	// Protected Routes - Menus
	menus := router.Group("/api/menus")
	menus.Use(middleware.TokenAuthentication())
	{
		menus.POST("/create", application.MenuController.CreateMenu)
		menus.POST("/list", application.MenuController.MenuList)
		menus.GET("/tree", application.MenuController.MenuTree)
		menus.GET("/details", application.MenuController.MenuDetails)
		menus.POST("/update", application.MenuController.UpdateMenu)
		menus.POST("/delete", application.MenuController.DeleteMenu)
	}

	// Protected Routes - Permissions
	permissions := router.Group("/api/permissions")
	permissions.Use(middleware.TokenAuthentication())
	{
		permissions.POST("/create", application.PermissionController.CreatePermission)
		permissions.POST("/list", application.PermissionController.PermissionList)
		permissions.GET("/by-menu", application.PermissionController.GetPermissionsByMenu)
		permissions.GET("/details", application.PermissionController.PermissionDetails)
		permissions.POST("/update", application.PermissionController.UpdatePermission)
		permissions.POST("/delete", application.PermissionController.DeletePermission)
		permissions.POST("/bulk-create", application.PermissionController.BulkCreatePermissions)
	}

	rolePemrission := router.Group("/api/role-permissions")
	permissions.Use(middleware.TokenAuthentication())
	{
		rolePemrission.POST("/list", application.PermissionController.CreatePermission)

	}

	products := router.Group("/api/products")
	products.Use(middleware.TokenAuthentication())
	{
		// Product CRUD endpoints
		products.POST("/create", application.ProductController.CreateProduct)
		products.POST("/list", application.ProductController.ProductList)
		products.GET("/details", application.ProductController.GetProduct)
		products.POST("/update", application.ProductController.UpdateProduct)
		products.POST("/delete", application.ProductController.DeleteProduct)

		// Product Image endpoints
		products.POST("/images/upload", application.ProductController.UploadImages)
		products.DELETE("/images/delete", application.ProductController.DeleteImage)
		products.POST("/images/set-main", application.ProductController.SetMainImage)

		// Product QR Code endpoints
		products.POST("/qr/generate", application.ProductController.GenerateQR)
	}

	logrus.Info("✅ All routes registered successfully")
	return router
}
