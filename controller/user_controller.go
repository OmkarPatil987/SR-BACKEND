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

type UserController interface {
	CreateUser(c *gin.Context)
	Login(c *gin.Context)
	UserList(c *gin.Context)
	UserDetails(c *gin.Context)
	UpdateUser(c *gin.Context)
	UpdateUserStatus(c *gin.Context)
	ChangePassword(c *gin.Context)
	DeleteUser(c *gin.Context)
}

type userController struct {
	userService service.UserService
}

func NewUserController(userService service.UserService) UserController {
	return &userController{userService: userService}
}

func (ctrl *userController) CreateUser(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("CreateUser@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.CreateUserRequest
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

	user, err := ctrl.userService.CreateUser(request, authUserId)
	if err != nil {
		logrus.Error("Error creating user:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "User created successfully", user)
}

func (ctrl *userController) Login(c *gin.Context) {
	logrus.Info("🔐 Login endpoint called")

	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("Login@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.LoginRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&request); err != nil {
		logrus.Error("Error decoding request body:", err)
		util.ValidationResponse(c, "Invalid request data")
		return
	}

	logrus.Infof("Login attempt for: %s", request.EmailOrMobile)

	validationResp := util.ValidateRequest(c, request)
	if validationResp != nil {
		util.ValidationResponse(c, validationResp.(string))
		return
	}

	loginResponse, err := ctrl.userService.Login(request)
	if err != nil {
		logrus.Error("Login error:", err)
		util.UnauthorizedResponse(c, err.Error())
		return
	}

	logrus.Info("✅ Login successful")

	// ✅ Consistent response format
	util.SuccessResponse(c, "Login successful", gin.H{
		"Token":     loginResponse.Token,
		"User":      loginResponse.User,
		"ExpiresAt": loginResponse.ExpiresAt,
	})
}

func (ctrl *userController) UserList(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("UserList@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.UserListRequest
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

	users, totalCount, filteredCount, err := ctrl.userService.GetUserList(request)
	if err != nil {
		logrus.Error("Error fetching user list:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.ListResponse(c, "Users fetched successfully", users, totalCount, filteredCount)
}

func (ctrl *userController) UserDetails(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("UserDetails@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	uuid := c.Query("uuid")
	if uuid == "" {
		util.ValidationResponse(c, "UUID is required")
		return
	}

	user, err := ctrl.userService.GetUserByUUID(uuid)
	if err != nil {
		logrus.Error("Error fetching user details:", err)
		util.NotFoundResponse(c, "User not found")
		return
	}

	util.SuccessResponse(c, "User details fetched successfully", user)
}

func (ctrl *userController) UpdateUser(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("UpdateUser@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.UpdateUserRequest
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

	user, err := ctrl.userService.UpdateUser(request, authUserId)
	if err != nil {
		logrus.Error("Error updating user:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "User updated successfully", user)
}

func (ctrl *userController) UpdateUserStatus(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("UpdateUserStatus@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.UpdateUserStatusRequest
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

	err := ctrl.userService.UpdateUserStatus(request, authUserId)
	if err != nil {
		logrus.Error("Error updating user status:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "User status updated successfully", nil)
}

func (ctrl *userController) ChangePassword(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("ChangePassword@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.ChangePasswordRequest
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

	err := ctrl.userService.ChangePassword(request)
	if err != nil {
		logrus.Error("Error changing password:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "Password changed successfully", nil)
}

func (ctrl *userController) DeleteUser(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("DeleteUser@panicInfo:", panicInfo)
			util.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
			return
		}
	}()

	var request dto.DeleteUserRequest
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

	err := ctrl.userService.DeleteUser(request, authUserId)
	if err != nil {
		logrus.Error("Error deleting user:", err)
		util.InternalServerErrorWithMessage(c, err.Error())
		return
	}

	util.SuccessResponse(c, "User deleted successfully", nil)
}
