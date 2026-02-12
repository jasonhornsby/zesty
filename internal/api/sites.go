package api

import (
	"errors"
	"net/http"
	"zest/internal/config"
	"zest/internal/storage"

	"github.com/gin-gonic/gin"
)

func (s *Server) handleListSiteConfigs(c *gin.Context) {
	configs, err := s.storage.ListSiteConfigs(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"sites": configs})
}

func (s *Server) handleGetSiteConfig(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug is required"})
		return
	}

	cfg, err := s.storage.GetSiteConfig(c.Request.Context(), slug)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "site config not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, cfg)
}

func (s *Server) handleSaveSiteConfig(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug is required"})
		return
	}

	var cfg config.SiteConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Path param slug overrides body; reject if client sends a differing slug
	if cfg.Slug != "" && cfg.Slug != slug {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug in body must match path param"})
		return
	}
	cfg.Slug = slug

	if err := s.storage.SaveSiteConfig(c.Request.Context(), cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"slug": slug, "status": "saved"})
}
