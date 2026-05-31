package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yourorg/go-rbac-api/internal/domain"
	"github.com/yourorg/go-rbac-api/internal/service"
	"github.com/yourorg/go-rbac-api/pkg/response"
)

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) Create(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	user, err := h.service.Register(req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Created(c, "User created", domain.UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Role:     domain.RoleResponse{ID: user.Role.ID, Name: user.Role.Name},
		IsActive: user.IsActive,
	})
}

func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid user id")
		return
	}

	user, err := h.service.GetByID(id)
	if err != nil {
		response.NotFound(c, "User not found")
		return
	}

	response.Success(c, "User retrieved", domain.UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Role:     domain.RoleResponse{ID: user.Role.ID, Name: user.Role.Name},
		IsActive: user.IsActive,
	})
}

func (h *UserHandler) GetAll(c *gin.Context) {
	page, limit, _ := parsePagination(c)
	search := c.Query("q")

	users, total, err := h.service.GetAll(search, page, limit)
	if err != nil {
		response.InternalError(c, "Failed to load users")
		return
	}

	items := make([]domain.UserResponse, len(users))
	for i, user := range users {
		items[i] = domain.UserResponse{
			ID:       user.ID,
			Name:     user.Name,
			Email:    user.Email,
			Role:     domain.RoleResponse{ID: user.Role.ID, Name: user.Role.Name},
			IsActive: user.IsActive,
		}
	}

	response.Success(c, "Users retrieved", gin.H{
		"items":      items,
		"pagination": paginationMeta(total, page, limit),
	})
}

func (h *UserHandler) Update(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid user id")
		return
	}

	var req domain.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	user, err := h.service.Update(id, req)
	if err != nil {
		if err.Error() == "user not found" {
			response.NotFound(c, "User not found")
			return
		}
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, "User updated", domain.UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Role:     domain.RoleResponse{ID: user.Role.ID, Name: user.Role.Name},
		IsActive: user.IsActive,
	})
}

func (h *UserHandler) Delete(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid user id")
		return
	}

	if err := h.service.Delete(id); err != nil {
		response.InternalError(c, "Failed to delete user")
		return
	}

	response.Success(c, "User deleted", nil)
}
