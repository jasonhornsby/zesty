package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) handleGetStatus(c *gin.Context) {
	status := s.orch.Status()
	c.JSON(http.StatusOK, status)
}
