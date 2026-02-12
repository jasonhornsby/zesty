package api

import (
	"net/http"
	"strconv"
	"zest/internal/orchestrator"
	"zest/internal/storage"

	"github.com/gin-gonic/gin"
)

type Server struct {
	router  *gin.Engine
	orch    *orchestrator.Orchestrator
	storage storage.Storage
}

func NewServer(orch *orchestrator.Orchestrator, storage storage.Storage) *Server {
	r := gin.Default()

	server := &Server{
		router:  r,
		orch:    orch,
		storage: storage,
	}

	server.setupRoutes()

	return server
}

func (s *Server) Start(addr string) error {
	return s.router.Run(addr)
}

func (s *Server) setupRoutes() {
	v1 := s.router.Group("/v1")
	{
		v1.GET("/items", s.handleGetItems)
	}

	admin := s.router.Group("/admin")
	{
		admin.GET("/status", s.handleGetStatus)
	}
}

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

func (s *Server) handleGetStatus(c *gin.Context) {
	status := s.orch.Status()
	c.JSON(http.StatusOK, status)
}
