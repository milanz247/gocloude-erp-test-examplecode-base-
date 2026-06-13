package main

import (
	"embed"
	"log"

	"go-cloud-erp/internal/config"
	"go-cloud-erp/internal/platform/database"
	"go-cloud-erp/internal/platform/logger"
	"go-cloud-erp/internal/server"

	_ "github.com/go-sql-driver/mysql"
)

// NOTE: Run `cd ui && npm run build` first to generate ui/out before building the binary.
//
//go:embed all:ui/out
var nextFS embed.FS

func main() {
	// 1. Load configurations (.env / OS environment fallback)
	cfg := config.Load()

	// 2. Initialize high-performance structured JSON logger
	logger.Init(cfg.Env)

	// 3. Initialize MySQL Connection Pool
	db, err := database.NewMySQLConnection(cfg)
	if err != nil {
		// DB offline → system starts in degraded / offline-POS mode
		logger.Log.Warn("MySQL server offline, starting without DB: " + err.Error())
	} else {
		defer db.Close()
		logger.Log.Info("MySQL Connection Pool successfully established")

		// 4. Auto-migrate: ensure all tables exist (idempotent, dev-friendly)
		if err := database.Migrate(db); err != nil {
			log.Fatalf("Database migration failed: %v", err)
		}
	}

	// 5. Initialize & Start Server (inject DB for module wiring)
	srv := server.NewServer(cfg, db)
	if err := srv.Start(nextFS); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}