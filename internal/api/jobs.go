package api

import (
	"errors"
	"net/http"
	"zest/internal/orchestrator"
	"zest/internal/storage"

	"github.com/gin-gonic/gin"
)

type enqueueRequest struct {
	SiteSlug string `json:"site_slug" binding:"required"`
	URL      string `json:"url" binding:"required"`
}

// handleEnqueueIndex godoc
// @Summary Enqueue index job
// @Tags admin
// @Param body body enqueueRequest true "Job request"
// @Success 200 {object} jobResponse
// @Failure 400 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /admin/jobs/index [post]
func (s *Server) handleEnqueueIndex(c *gin.Context) {
	var req enqueueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cfg, err := s.storage.GetSiteConfig(c.Request.Context(), req.SiteSlug)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "site config not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	result, err := s.orch.Enqueue(c.Request.Context(), req.SiteSlug, cfg.Version, orchestrator.JobTypeIndex, req.URL, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	status := "enqueued"
	if !result.Enqueued {
		status = "skipped"
	}
	c.JSON(http.StatusOK, gin.H{"job_id": result.JobID, "status": status})
}

// handleEnqueueScrape godoc
// @Summary Enqueue scrape job
// @Tags admin
// @Param body body enqueueRequest true "Job request"
// @Success 200 {object} jobResponse
// @Failure 400 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /admin/jobs/scrape [post]
func (s *Server) handleEnqueueScrape(c *gin.Context) {
	var req enqueueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cfg, err := s.storage.GetSiteConfig(c.Request.Context(), req.SiteSlug)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "site config not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	result, err := s.orch.Enqueue(c.Request.Context(), req.SiteSlug, cfg.Version, orchestrator.JobTypeScrape, req.URL, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	status := "enqueued"
	if !result.Enqueued {
		status = "skipped"
	}
	c.JSON(http.StatusOK, gin.H{"job_id": result.JobID, "status": status})
}
