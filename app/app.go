package app

import (
	"cmrf-campmgmt-backend/controller"
	"cmrf-campmgmt-backend/repository"
	"cmrf-campmgmt-backend/service"
)

// App holds all application controllers
type App struct {
	UserController       controller.UserController
	RoleController       controller.RoleController
	MenuController       controller.MenuController
	PermissionController controller.PermissionController
	ProductController    controller.ProductController // Add this

}

// InitApp initializes the application with dependency injection
func InitApp() *App {
	// Initialize repositories
	userRepo := repository.NewUserRepository()
	roleRepo := repository.NewRoleRepository()
	menuRepo := repository.NewMenuRepository()
	permissionRepo := repository.NewPermissionRepository()
	productRepo := repository.NewProductRepository()

	// Initialize services
	userService := service.NewUserService(userRepo)
	roleService := service.NewRoleService(roleRepo)
	menuService := service.NewMenuService(menuRepo)
	permissionService := service.NewPermissionService(permissionRepo)
	productService := service.NewProductService(productRepo)

	// Initialize controllers
	userController := controller.NewUserController(userService)
	roleController := controller.NewRoleController(roleService)
	menuController := controller.NewMenuController(menuService)
	permissionController := controller.NewPermissionController(permissionService)

	productController := controller.NewProductController(productService)
	return &App{
		UserController:       userController,
		RoleController:       roleController,
		MenuController:       menuController,
		PermissionController: permissionController,
		ProductController:    productController,
	}
}
