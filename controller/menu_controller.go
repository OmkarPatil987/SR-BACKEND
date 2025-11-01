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

type MenuController interface {
	CreateMenu(c *gin.Context)
	MenuList(c *gin.Context)
	MenuTree(c *gin.Context)
	MenuDetails(c *gin.Context)
	UpdateMenu(c *gin.Context)
	DeleteMenu(c *gin.Context)
}

type menuController struct {
	menuService service.MenuService
}

func NewMenuController(menuService service.MenuService) MenuController {
	return &menuController{menuService: menuService}
}

func (ctrl *menuController) CreateMenu(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("CreateMenu@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.CreateMenuRequest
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

	menu, err := ctrl.menuService.CreateMenu(request, authUserId)
	if err != nil {
		logrus.Error("Error creating menu:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Menu created successfully", menu)
}

func (ctrl *menuController) MenuList(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("MenuList@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.MenuListRequest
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

	menus, totalCount, filteredCount, err := ctrl.menuService.GetMenuList(request)
	if err != nil {
		logrus.Error("Error fetching menu list:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.ListResponse(c, "Menus fetched successfully", menus, totalCount, filteredCount)
}

func (ctrl *menuController) MenuTree(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("MenuTree@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	menus, err := ctrl.menuService.GetMenuTree()
	if err != nil {
		logrus.Error("Error fetching menu tree:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Menu tree fetched successfully", menus)
}

func (ctrl *menuController) MenuDetails(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("MenuDetails@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	uuid := c.Query("uuid")
	if uuid == "" {
		util.ValidationResponse(c, "UUID is required")
		return
	}

	menu, err := ctrl.menuService.GetMenuByUUID(uuid)
	if err != nil {
		logrus.Error("Error fetching menu details:", err)
		util.NotFoundResponse(c, "Menu not found")
		return
	}

	util.SuccessResponse(c, "Menu details fetched successfully", menu)
}

func (ctrl *menuController) UpdateMenu(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("UpdateMenu@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.UpdateMenuRequest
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

	menu, err := ctrl.menuService.UpdateMenu(request, authUserId)
	if err != nil {
		logrus.Error("Error updating menu:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Menu updated successfully", menu)
}

func (ctrl *menuController) DeleteMenu(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("DeleteMenu@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.DeleteMenuRequest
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

	err := ctrl.menuService.DeleteMenu(request, authUserId)
	if err != nil {
		logrus.Error("Error deleting menu:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Menu deleted successfully", nil)
}
