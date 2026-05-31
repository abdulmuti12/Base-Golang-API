package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yourorg/go-rbac-api/internal/domain"
	"github.com/yourorg/go-rbac-api/internal/service"
	"github.com/yourorg/go-rbac-api/pkg/response"
)

type CategoryHandler struct {
	service *service.CategoryService
}

func NewCategoryHandler(service *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: service}
}

func (h *CategoryHandler) Create(c *gin.Context) {
	var req domain.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	category, err := h.service.Create(req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Created(c, "Category created", category)
}

func (h *CategoryHandler) GetByID(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid category id")
		return
	}

	category, err := h.service.GetByID(id)
	if err != nil {
		response.NotFound(c, "Category not found")
		return
	}

	response.Success(c, "Category retrieved", category)
}

func (h *CategoryHandler) GetAll(c *gin.Context) {
	page, limit, _ := parsePagination(c)
	search := c.Query("q")

	categories, total, err := h.service.GetAll(search, page, limit)
	if err != nil {
		response.InternalError(c, "Failed to load categories")
		return
	}

	response.Success(c, "Categories retrieved", gin.H{
		"items":      categories,
		"pagination": paginationMeta(total, page, limit),
	})
}

func (h *CategoryHandler) Update(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid category id")
		return
	}

	var req domain.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload")
		return
	}

	category, err := h.service.Update(id, req)
	if err != nil {
		if err.Error() == "category not found" {
			response.NotFound(c, "Category not found")
			return
		}
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, "Category updated", category)
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "Invalid category id")
		return
	}

	if err := h.service.Delete(id); err != nil {
		response.InternalError(c, "Failed to delete category")
		return
	}

	response.Success(c, "Category deleted", nil)
}
