package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func parseIDParam(c *gin.Context) (uuid.UUID, error) {
	return uuid.Parse(c.Param("id"))
}

func parsePagination(c *gin.Context) (page, limit, offset int) {
	page = 1
	limit = 20

	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	offset = (page - 1) * limit
	return
}

func paginationMeta(total int64, page, limit int) gin.H {
	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return gin.H{
		"page":        page,
		"limit":       limit,
		"total_items": total,
		"total_pages": totalPages,
	}
}
