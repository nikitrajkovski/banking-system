package api

import (
	"banking-system-go/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gorm.io/gorm"
)

type Server struct {
	config config.Config
	db     *gorm.DB
	router *gin.Engine
}

func NewServer(cfg config.Config, db *gorm.DB) *Server {
	registerMetrics()
	server := &Server{
		config: cfg,
		db:     db,
		router: gin.Default(),
	}
	server.router.Use(metricsMiddleware())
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
	s.router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := s.router.Group("/api/v1")
	auth := api.Group("/auth")
	auth.POST("/register", s.register)
	auth.POST("/login", s.login)

	protected := api.Group("")
	protected.Use(s.authMiddleware())
	protected.GET("/auth/me", s.me)
	protected.GET("/users/:id", s.getUserProfile)
	protected.PATCH("/users/:id/status", requireAdmin(), s.updateUserStatus)
	protected.POST("/accounts", s.openAccount)
	protected.GET("/accounts/:id", s.getAccount)
	protected.GET("/accounts/:id/balance", s.getAccountBalance)
	protected.GET("/accounts/:id/statement", s.getAccountStatement)
	protected.POST("/transactions/deposit", s.deposit)
	protected.POST("/transactions/withdraw", s.withdraw)
	protected.GET("/transactions/:id", s.getTransaction)
	protected.GET("/transactions", s.listTransactions)
	protected.POST("/transfers", s.transfer)
	protected.GET("/merchants", s.listMerchants)
	protected.POST("/merchants", requireAdmin(), s.createMerchant)
	protected.POST("/purchases", s.purchase)
	protected.GET("/fraud-checks", requireAdmin(), s.listFraudChecks)
	protected.GET("/audit-logs", requireAdmin(), s.listAuditLogs)
	protected.PATCH("/admin/accounts/:id/freeze", requireAdmin(), s.freezeAccount)
	protected.PATCH("/admin/accounts/:id/activate", requireAdmin(), s.activateAccount)
	protected.GET("/admin/stats", requireAdmin(), s.getAdminStats)
}
