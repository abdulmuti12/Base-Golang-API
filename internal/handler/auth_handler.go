package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourorg/go-rbac-api/internal/domain"
	"github.com/yourorg/go-rbac-api/internal/service"
	"github.com/yourorg/go-rbac-api/pkg/jwt"
	"github.com/yourorg/go-rbac-api/pkg/response"
)

type AuthHandler struct {
	userService *service.UserService
}

func NewAuthHandler(userService *service.UserService) *AuthHandler {
	return &AuthHandler{userService: userService}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	user, err := h.userService.Login(req.Email, req.Password)
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}

	token, err := jwt.GenerateToken(user.ID.String(), user.Email, user.Role.Name)
	if err != nil {
		response.InternalError(c, "Failed to generate token")
		return
	}

	response.Success(c, "Login successful", domain.LoginResponse{
		Token: token,
		User: domain.UserResponse{
			ID:       user.ID,
			Name:     user.Name,
			Email:    user.Email,
			Role:     domain.RoleResponse{ID: user.Role.ID, Name: user.Role.Name},
			IsActive: user.IsActive,
		},
	})
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	user, err := h.userService.Register(req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Created(c, "User created successfully", domain.UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Role:     domain.RoleResponse{ID: user.Role.ID, Name: user.Role.Name},
		IsActive: user.IsActive,
	})
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "Unauthorized")
		return
	}

	userID, err := uuid.Parse(userIDRaw.(string))
	if err != nil {
		response.Unauthorized(c, "Invalid user token")
		return
	}

	user, err := h.userService.GetByID(userID)
	if err != nil {
		response.NotFound(c, "User not found")
		return
	}

	response.Success(c, "Profile retrieved", domain.UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Role:     domain.RoleResponse{ID: user.Role.ID, Name: user.Role.Name},
		IsActive: user.IsActive,
	})
}

