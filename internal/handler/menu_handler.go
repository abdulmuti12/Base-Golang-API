package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yourorg/go-rbac-api/internal/domain"
	"github.com/yourorg/go-rbac-api/internal/service"
	"github.com/yourorg/go-rbac-api/pkg/response"
)

type MenuHandler struct {
	service *service.MenuService
}

func NewMenuHandler(service *service.MenuService) *MenuHandler {
	return &MenuHandler{service: service}
}

func (h *MenuHandler) Create(c *gin.Context) {
	var req domain.CreateMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	menu, err := h.service.Create(req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Created(c, "Menu created", menu)
}

func (h *MenuHandler) GetByID(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid menu id")
		return
	}

	menu, err := h.service.GetByID(id)
	if err != nil {
		response.NotFound(c, "Menu not found")
		return
	}

	response.Success(c, "Menu retrieved", menu)
}

func (h *MenuHandler) GetAll(c *gin.Context) {
	page, limit, _ := parsePagination(c)
	search := c.Query("q")

	menus, total, err := h.service.GetAll(search, page, limit)
	if err != nil {
		response.InternalError(c, "Failed to load menus")
		return
	}

	response.Success(c, "Menus retrieved", gin.H{
		"items":      menus,
		"pagination": paginationMeta(total, page, limit),
	})
}

func (h *MenuHandler) GetByRole(c *gin.Context) {
	roleRaw, ok := c.Get("role")
	if !ok {
		response.Forbidden(c, "Forbidden: role not found")
		return
	}

	roleName, ok := roleRaw.(string)
	if !ok || roleName == "" {
		response.Forbidden(c, "Forbidden: invalid role")
		return
	}

	menus, err := h.service.GetByRole(roleName)
	if err != nil {
		response.InternalError(c, "Failed to load menus")
		return
	}

	var filtered []domain.Menu
	for _, m := range menus {
		if m.IsActive {
			filtered = append(filtered, m)
		}
	}

	response.Success(c, "Menus retrieved", filtered)
}

func (h *MenuHandler) Update(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid menu id")
		return
	}

	var req domain.UpdateMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	menu, err := h.service.Update(id, req)
	if err != nil {
		if err.Error() == "menu not found" {
			response.NotFound(c, "Menu not found")
			return
		}
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, "Menu updated", menu)
}

func (h *MenuHandler) Delete(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid menu id")
		return
	}

	if err := h.service.Delete(id); err != nil {
		response.InternalError(c, "Failed to delete menu")
		return
	}

	response.Success(c, "Menu deleted", nil)
}
