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

type PermissionController interface {
	CreatePermission(c *gin.Context)
	PermissionList(c *gin.Context)
	GetPermissionsByMenu(c *gin.Context)
	PermissionDetails(c *gin.Context)
	UpdatePermission(c *gin.Context)
	DeletePermission(c *gin.Context)
	BulkCreatePermissions(c *gin.Context)
}

type permissionController struct {
	permissionService service.PermissionService
}

func NewPermissionController(permissionService service.PermissionService) PermissionController {
	return &permissionController{permissionService: permissionService}
}

func (ctrl *permissionController) CreatePermission(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("CreatePermission@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.CreatePermissionRequest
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

	permission, err := ctrl.permissionService.CreatePermission(request, authUserId)
	if err != nil {
		logrus.Error("Error creating permission:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Permission created successfully", permission)
}

func (ctrl *permissionController) PermissionList(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("PermissionList@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.PermissionListRequest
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

	permissions, totalCount, filteredCount, err := ctrl.permissionService.GetPermissionList(request)
	if err != nil {
		logrus.Error("Error fetching permission list:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.ListResponse(c, "Permissions fetched successfully", permissions, totalCount, filteredCount)
}

func (ctrl *permissionController) GetPermissionsByMenu(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("GetPermissionsByMenu@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	menuIDStr := c.Query("menu_id")
	if menuIDStr == "" {
		util.ValidationResponse(c, "menu_id is required")
		return
	}

	menuID, err := strconv.Atoi(menuIDStr)
	if err != nil {
		util.ValidationResponse(c, "Invalid menu_id")
		return
	}

	permissions, err := ctrl.permissionService.GetPermissionsByMenu(menuID)
	if err != nil {
		logrus.Error("Error fetching permissions by menu:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Permissions fetched successfully", permissions)
}

func (ctrl *permissionController) PermissionDetails(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("PermissionDetails@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	uuid := c.Query("uuid")
	if uuid == "" {
		util.ValidationResponse(c, "UUID is required")
		return
	}

	permission, err := ctrl.permissionService.GetPermissionByUUID(uuid)
	if err != nil {
		logrus.Error("Error fetching permission details:", err)
		util.NotFoundResponse(c, "Permission not found")
		return
	}

	util.SuccessResponse(c, "Permission details fetched successfully", permission)
}

func (ctrl *permissionController) UpdatePermission(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("UpdatePermission@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.UpdatePermissionRequest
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

	permission, err := ctrl.permissionService.UpdatePermission(request)
	if err != nil {
		logrus.Error("Error updating permission:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Permission updated successfully", permission)
}

func (ctrl *permissionController) DeletePermission(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("DeletePermission@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.DeletePermissionRequest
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

	err := ctrl.permissionService.DeletePermission(request)
	if err != nil {
		logrus.Error("Error deleting permission:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Permission deleted successfully", nil)
}

func (ctrl *permissionController) BulkCreatePermissions(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("BulkCreatePermissions@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.BulkCreatePermissionsRequest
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

	err := ctrl.permissionService.BulkCreatePermissions(request, authUserId)
	if err != nil {
		logrus.Error("Error bulk creating permissions:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Permissions created successfully", nil)
}
