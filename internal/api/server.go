package api

import (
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
		v1.GET("/items/:id", s.handleGetItemByID)
	}

	admin := s.router.Group("/admin")
	{
		admin.GET("/status", s.handleGetStatus)
		admin.GET("/sites", s.handleListSiteConfigs)
		admin.GET("/sites/:slug", s.handleGetSiteConfig)
		admin.PUT("/sites/:slug", s.handleSaveSiteConfig)
		admin.POST("/jobs/index", s.handleEnqueueIndex)
		admin.POST("/jobs/scrape", s.handleEnqueueScrape)
	}
}
