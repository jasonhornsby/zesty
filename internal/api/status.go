package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// handleGetStatus godoc
// @Summary Get orchestrator status
// @Tags admin
// @Success 200 {object} statusResponse
// @Router /admin/status [get]
func (s *Server) handleGetStatus(c *gin.Context) {
	status := s.orch.Status()
	c.JSON(http.StatusOK, status)
}
