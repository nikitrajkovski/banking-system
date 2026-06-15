package api

import (
	"banking-system-go/internal/config"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Server struct {
	config config.Config
	db     *gorm.DB
	router *gin.Engine
}

func NewServer(cfg config.Config, db *gorm.DB) *Server {
	server := &Server{
		config: cfg,
		db:     db,
		router: gin.Default(),
	}
	server.registerRoutes()
	return server
}

func (s *Server) Router() *gin.Engine {
	return s.router
}

func (s *Server) Run() error {
	return s.router.Run(":" + s.config.Port)
}

func (s *Server) registerRoutes() {
	s.router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"status": "UP"})
	})
}
