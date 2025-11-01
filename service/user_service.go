package service

import (
	"cmrf-campmgmt-backend/database"
	"cmrf-campmgmt-backend/dto"
	"cmrf-campmgmt-backend/model"
	"cmrf-campmgmt-backend/repository"
	"cmrf-campmgmt-backend/util" // ← ADD THIS IMPORT
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService interface {
	CreateUser(request dto.CreateUserRequest, createdBy int) (*dto.UserResponse, error)
	Login(request dto.LoginRequest) (*dto.LoginResponse, error)
	GetUserList(request dto.UserListRequest) ([]dto.UserResponse, int64, int64, error)
	GetUserByUUID(uuid string) (*dto.UserResponse, error)
	UpdateUser(request dto.UpdateUserRequest, updatedBy int) (*dto.UserResponse, error)
	UpdateUserStatus(request dto.UpdateUserStatusRequest, updatedBy int) error
	ChangePassword(request dto.ChangePasswordRequest) error
	DeleteUser(request dto.DeleteUserRequest, deletedBy int) error
}

type userService struct {
	userRepo repository.UserRepository
}

var UserServices UserService

func InitUserService() {
	UserServices = NewUserService(repository.NewUserRepository())
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) CreateUser(request dto.CreateUserRequest, createdBy int) (*dto.UserResponse, error) {
	tx := database.CampMgmt.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// Check if email already exists
	if _, err := s.userRepo.GetUserByEmail(request.Email); err == nil {
		tx.Rollback()
		return nil, fmt.Errorf("email already exists")
	}

	// Check if mobile already exists
	if _, err := s.userRepo.GetUserByMobile(request.Mobile); err == nil {
		tx.Rollback()
		return nil, fmt.Errorf("mobile number already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := model.User{
		UUID:      uuid.New().String(),
		Name:      request.Name,
		Email:     request.Email,
		Mobile:    request.Mobile,
		Password:  string(hashedPassword),
		UserType:  request.UserType,
		IsActive:  true,
		CreatedBy: createdBy,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.userRepo.CreateUser(tx, &user); err != nil {
		tx.Rollback()
		return nil, err
	}

	// Assign roles
	if err := s.userRepo.AssignRolesToUser(tx, user.ID, request.RoleIDs, createdBy); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	return s.GetUserByUUID(user.UUID)
}

func (s *userService) Login(request dto.LoginRequest) (*dto.LoginResponse, error) {
	logrus.Info("🔐 Login service called for:", request.EmailOrMobile)

	// Find user by email or mobile
	user, err := s.userRepo.GetUserByEmailOrMobile(request.EmailOrMobile)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			logrus.Error("User not found:", request.EmailOrMobile)
			return nil, fmt.Errorf("invalid credentials")
		}
		logrus.Error("Database error:", err)
		return nil, err
	}

	logrus.Info("✅ User found:", user.Email)

	// Check if user is active
	if !user.IsActive {
		logrus.Warn("User account is inactive:", user.Email)
		return nil, fmt.Errorf("user account is inactive")
	}

	// Verify password
	logrus.Info("🔑 Verifying password...")
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		logrus.Error("Password mismatch for user:", user.Email)
		return nil, fmt.Errorf("invalid credentials")
	}

	logrus.Info("✅ Password verified")

	// Generate JWT token
	logrus.Info("🎫 Generating JWT token...")
	token, err := util.GenerateToken(user.ID, user.UUID, user.UserType, "")
	if err != nil {
		logrus.Error("Failed to generate token:", err)
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	logrus.Info("✅ Token generated")

	// Fetch user details
	userResponse, err := s.userRepo.GetUserDetailsByUUID(user.UUID)
	if err != nil {
		return nil, err
	}

	logrus.Info("✅ Login successful for:", user.Email)
	const TokenExpiryDuration = time.Hour * 24

	return &dto.LoginResponse{
		Token:     token,
		User:      *userResponse,
		ExpiresAt: time.Now().Add(TokenExpiryDuration),
	}, nil
}

func (s *userService) GetUserList(request dto.UserListRequest) ([]dto.UserResponse, int64, int64, error) {
	return s.userRepo.GetUserList(request)
}

func (s *userService) GetUserByUUID(uuid string) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetUserByUUID(uuid)
	if err != nil {
		return nil, err
	}

	// Fetch roles
	roles, err := s.userRepo.GetUserRoles(user.ID)
	if err != nil {
		logrus.Error("Failed to fetch user roles:", err)
		roles = []dto.RoleBasic{}
	}

	// Build response
	response := &dto.UserResponse{
		ID:     user.ID,
		UUID:   user.UUID,
		Name:   user.Name,
		Email:  user.Email,
		Mobile: user.Mobile,
		// UserType:          user.UserType,
		Roles:             roles,
		IsActive:          user.IsActive,
		IsPasswordChanged: user.IsPasswordChanged,
		CreatedBy:         user.CreatedBy,
		CreatedAt:         user.CreatedAt,
		UpdatedAt:         user.UpdatedAt,
	}

	return response, nil
}

func (s *userService) UpdateUser(request dto.UpdateUserRequest, updatedBy int) (*dto.UserResponse, error) {
	tx := database.CampMgmt.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// Get existing user
	user, err := s.userRepo.GetUserByUUID(request.UUID)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("user not found")
	}

	// Check email uniqueness (if changed)
	if user.Email != request.Email {
		if _, err := s.userRepo.GetUserByEmail(request.Email); err == nil {
			tx.Rollback()
			return nil, fmt.Errorf("email already exists")
		}
	}

	// Check mobile uniqueness (if changed)
	if user.Mobile != request.Mobile {
		if _, err := s.userRepo.GetUserByMobile(request.Mobile); err == nil {
			tx.Rollback()
			return nil, fmt.Errorf("mobile number already exists")
		}
	}

	// Update user fields
	user.Name = request.Name
	user.Email = request.Email
	user.Mobile = request.Mobile
	user.UserType = request.UserType
	user.UpdatedBy = updatedBy
	user.UpdatedAt = time.Now()

	if request.IsActive != nil {
		user.IsActive = *request.IsActive
	}

	if err := s.userRepo.UpdateUser(tx, user); err != nil {
		tx.Rollback()
		return nil, err
	}

	// Update roles
	if err := s.userRepo.AssignRolesToUser(tx, user.ID, request.RoleIDs, updatedBy); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	return s.GetUserByUUID(user.UUID)
}

func (s *userService) UpdateUserStatus(request dto.UpdateUserStatusRequest, updatedBy int) error {
	return s.userRepo.UpdateUserStatus(request.UUID, request.IsActive)
}

func (s *userService) ChangePassword(request dto.ChangePasswordRequest) error {
	user, err := s.userRepo.GetUserByUUID(request.UUID)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.CurrentPassword)); err != nil {
		return fmt.Errorf("current password is incorrect")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	user.Password = string(hashedPassword)
	user.IsPasswordChanged = true
	user.UpdatedAt = time.Now()

	tx := database.CampMgmt.Begin()
	if err := s.userRepo.UpdateUser(tx, user); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (s *userService) DeleteUser(request dto.DeleteUserRequest, deletedBy int) error {
	return s.userRepo.DeleteUser(request.UUID, deletedBy)
}
