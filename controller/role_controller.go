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

type RoleController interface {
	CreateRole(c *gin.Context)
	RoleList(c *gin.Context)
	RoleDetails(c *gin.Context)
	GetRolesByUserType(c *gin.Context)
	UpdateRole(c *gin.Context)
	DeleteRole(c *gin.Context)
	AssignPermissions(c *gin.Context)
}

type roleController struct {
	roleService service.RoleService
}

func NewRoleController(roleService service.RoleService) RoleController {
	return &roleController{roleService: roleService}
}

func (ctrl *roleController) CreateRole(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("CreateRole@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.CreateRoleRequest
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

	role, err := ctrl.roleService.CreateRole(request, authUserId)
	if err != nil {
		logrus.Error("Error creating role:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Role created successfully", role)
}

func (ctrl *roleController) RoleList(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("RoleList@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.RoleListRequest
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

	roles, totalCount, filteredCount, err := ctrl.roleService.GetRoleList(request)
	if err != nil {
		logrus.Error("Error fetching role list:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.ListResponse(c, "Roles fetched successfully", roles, totalCount, filteredCount)
}

func (ctrl *roleController) RoleDetails(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("RoleDetails@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	uuid := c.Query("uuid")
	if uuid == "" {
		util.ValidationResponse(c, "UUID is required")
		return
	}

	role, err := ctrl.roleService.GetRoleByUUID(uuid)
	if err != nil {
		logrus.Error("Error fetching role details:", err)
		util.NotFoundResponse(c, "Role not found")
		return
	}

	util.SuccessResponse(c, "Role details fetched successfully", role)
}

func (ctrl *roleController) GetRolesByUserType(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("GetRolesByUserType@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	userTypeStr := c.Query("user_type")
	if userTypeStr == "" {
		util.ValidationResponse(c, "user_type is required")
		return
	}

	userType, err := strconv.Atoi(userTypeStr)
	if err != nil {
		util.ValidationResponse(c, "Invalid user_type")
		return
	}

	roles, err := ctrl.roleService.GetRolesByUserType(userType)
	if err != nil {
		logrus.Error("Error fetching roles by user type:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Roles fetched successfully", roles)
}

func (ctrl *roleController) UpdateRole(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("UpdateRole@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.UpdateRoleRequest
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

	role, err := ctrl.roleService.UpdateRole(request, authUserId)
	if err != nil {
		logrus.Error("Error updating role:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Role updated successfully", role)
}

func (ctrl *roleController) DeleteRole(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("DeleteRole@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.DeleteRoleRequest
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

	err := ctrl.roleService.DeleteRole(request, authUserId)
	if err != nil {
		logrus.Error("Error deleting role:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Role deleted successfully", nil)
}

func (ctrl *roleController) AssignPermissions(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("AssignPermissions@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.AssignPermissionsRequest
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

	err := ctrl.roleService.AssignPermissions(request, authUserId)
	if err != nil {
		logrus.Error("Error assigning permissions:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Permissions assigned successfully", nil)
}
