package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yourorg/go-rbac-api/internal/domain"
	"github.com/yourorg/go-rbac-api/internal/service"
	"github.com/yourorg/go-rbac-api/pkg/response"
)

type PermissionHandler struct {
	service *service.PermissionService
}

func NewPermissionHandler(service *service.PermissionService) *PermissionHandler {
	return &PermissionHandler{service: service}
}

func (h *PermissionHandler) Create(c *gin.Context) {
	var req domain.CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	permission, err := h.service.Create(req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Created(c, "Permission created", permission)
}

func (h *PermissionHandler) GetByID(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid permission id")
		return
	}

	permission, err := h.service.GetByID(id)
	if err != nil {
		response.NotFound(c, "Permission not found")
		return
	}

	response.Success(c, "Permission retrieved", permission)
}

func (h *PermissionHandler) GetAll(c *gin.Context) {
	page, limit, _ := parsePagination(c)
	search := c.Query("q")

	permissions, total, err := h.service.GetAll(search, page, limit)
	if err != nil {
		response.InternalError(c, "Failed to load permissions")
		return
	}

	response.Success(c, "Permissions retrieved", gin.H{
		"items":      permissions,
		"pagination": paginationMeta(total, page, limit),
	})
}

func (h *PermissionHandler) Update(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid permission id")
		return
	}

	var req domain.UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	permission, err := h.service.Update(id, req)
	if err != nil {
		if err.Error() == "permission not found" {
			response.NotFound(c, "Permission not found")
			return
		}
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, "Permission updated", permission)
}

func (h *PermissionHandler) Delete(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid permission id")
		return
	}

	if err := h.service.Delete(id); err != nil {
		response.InternalError(c, "Failed to delete permission")
		return
	}

	response.Success(c, "Permission deleted", nil)
}
