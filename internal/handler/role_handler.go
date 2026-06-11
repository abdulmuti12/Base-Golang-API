package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yourorg/go-rbac-api/internal/domain"
	"github.com/yourorg/go-rbac-api/internal/service"
	"github.com/yourorg/go-rbac-api/pkg/response"
)

type RoleHandler struct {
	service *service.RoleService
}

func NewRoleHandler(service *service.RoleService) *RoleHandler {
	return &RoleHandler{service: service}
}

func (h *RoleHandler) Create(c *gin.Context) {
	var req domain.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	role, err := h.service.Create(req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Created(c, "Role created", domain.RoleResponse{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
	})
}

func (h *RoleHandler) GetByID(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid role id")
		return
	}

	role, err := h.service.GetByID(id)
	if err != nil {
		if err.Error() == "role not found" {
			response.NotFound(c, "Role not found")
			return
		}
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, "Role retrieved", domain.RoleResponse{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: role.Permissions,
		Menus:       role.Menus,
	})
}

func (h *RoleHandler) GetAll(c *gin.Context) {
	page, limit, _ := parsePagination(c)
	search := c.Query("q")

	roles, total, err := h.service.GetAll(search, page, limit)
	if err != nil {
		response.InternalError(c, "Failed to load roles")
		return
	}

	items := make([]domain.RoleResponse, len(roles))
	for i, role := range roles {
		items[i] = domain.RoleResponse{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
		}
	}

	response.Success(c, "Roles retrieved", gin.H{
		"items":      items,
		"pagination": paginationMeta(total, page, limit),
	})
}

func (h *RoleHandler) Update(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid role id")
		return
	}

	var req domain.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	role, err := h.service.Update(id, req)
	if err != nil {
		if err.Error() == "role not found" {
			response.NotFound(c, "Role not found")
			return
		}
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, "Role updated", domain.RoleResponse{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
	})
}

func (h *RoleHandler) Delete(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid role id")
		return
	}

	if err := h.service.Delete(id); err != nil {
		response.InternalError(c, "Failed to delete role")
		return
	}

	response.Success(c, "Role deleted", nil)
}

func (h *RoleHandler) AssignPermissions(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid role id")
		return
	}

	var req domain.AssignPermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	if err := h.service.AssignPermissions(id, req.PermissionIDs); err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, "Permissions assigned", nil)
}

func (h *RoleHandler) AssignMenus(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid role id")
		return
	}

	var req domain.AssignMenusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	if err := h.service.AssignMenus(id, req.MenuIDs); err != nil {
		response.InternalError(c, err.Error())
		return
	}

	role, err := h.service.GetByID(id)
	if err != nil {
		response.InternalError(c, "Failed to load role after assignment")
		return
	}

	response.Success(c, "Menus assigned", domain.RoleResponse{
		ID:    role.ID,
		Name:  role.Name,
		Menus: role.Menus,
	})
}
