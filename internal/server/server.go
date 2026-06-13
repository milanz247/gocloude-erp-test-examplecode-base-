package server

import (
	"database/sql"
	"embed"
	"go-cloud-erp/internal/config"
	"go-cloud-erp/internal/platform/logger"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
)

// Server holds the HTTP engine, config, and shared infrastructure dependencies.
type Server struct {
	router *gin.Engine
	cfg    *config.Config
	db     *sql.DB // injected — may be nil if DB is offline (offline POS mode)
}

// NewServer constructs the server with all infrastructure dependencies injected.
func NewServer(cfg *config.Config, db *sql.DB) *Server {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	return &Server{
		router: gin.Default(),
		cfg:    cfg,
		db:     db,
	}
}

func (s *Server) Start(nextFS embed.FS) error {
	// Routing සැකසීම
	s.SetupRoutes(nextFS)

	port := s.cfg.Port
	if port == "" {
		port = "8080"
	}

	logger.Log.Info("Starting single-binary server", slog.String("port", port), slog.String("env", s.cfg.Env))

	// Suppress the default os.Exit(1) logger — use our structured logger instead
	_ = os.Stdout
	return s.router.Run(":" + port)
}