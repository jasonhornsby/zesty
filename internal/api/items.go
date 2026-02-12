package api

import (
	"errors"
	"net/http"
	"strconv"
	"zest/internal/storage"

	"github.com/gin-gonic/gin"
)

// handleGetItems godoc
// @Summary List items
// @Tags items
// @Param schema_name query string false "Filter by schema"
// @Param site_slug query string false "Filter by site slug"
// @Param limit query int false "Page size" default(50)
// @Param offset query int false "Pagination offset" default(0)
// @Success 200 {object} itemsListResponse
// @Failure 500 {object} errorResponse
// @Router /v1/items [get]
func (s *Server) handleGetItems(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	params := storage.GetItemsParams{
		SchemaName: c.Query("schema_name"),
		SiteSlug:   c.Query("site_slug"),
		Limit:      limit,
		Offset:     offset,
	}

	items, err := s.storage.GetItems(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":  items,
		"count":  len(items),
		"limit":  limit,
		"offset": offset,
	})
}

// handleGetItemByID godoc
// @Summary Get item by ID
// @Tags items
// @Param id path string true "Item ID"
// @Success 200 {object} storage.Item
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /v1/items/{id} [get]
func (s *Server) handleGetItemByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	item, err := s.storage.GetItemByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, item)
}
