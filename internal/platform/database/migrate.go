package database

import (
	"database/sql"
	"fmt"

	"go-cloud-erp/internal/platform/logger"
)

// Migrate runs idempotent DDL statements to ensure all required tables exist.
// This is NOT a migration tool — it is a dev-convenience bootstrapper.
// In production, use proper migrations (golang-migrate, Flyway, etc.).
func Migrate(db *sql.DB) error {
	statements := []struct {
		name string
		ddl  string
	}{
		{
			name: "stores",
			ddl: `
				CREATE TABLE IF NOT EXISTS stores (
					id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
					name       VARCHAR(150)               NOT NULL,
					code       VARCHAR(20)                NOT NULL UNIQUE,
					type       ENUM('branch','warehouse') NOT NULL DEFAULT 'branch',
					phone      VARCHAR(30)                NOT NULL DEFAULT '',
					email      VARCHAR(100)               NOT NULL DEFAULT '',
					address    TEXT                       NOT NULL DEFAULT '',
					city       VARCHAR(100)               NOT NULL DEFAULT '',
					is_active  TINYINT(1)                 NOT NULL DEFAULT 1,
					created_at DATETIME                   NOT NULL DEFAULT CURRENT_TIMESTAMP,
					updated_at DATETIME                   NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
					INDEX idx_stores_code     (code),
					INDEX idx_stores_type     (type),
					INDEX idx_stores_is_active(is_active)
				) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,
		},
	}

	for _, s := range statements {
		if _, err := db.Exec(s.ddl); err != nil {
			return fmt.Errorf("migrate table %q: %w", s.name, err)
		}
		logger.Log.Info("migration OK: table " + s.name)
	}
	return nil
}
