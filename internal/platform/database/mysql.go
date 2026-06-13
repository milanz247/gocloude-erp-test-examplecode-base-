package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"go-cloud-erp/internal/config"
)

// NewMySQLConnection initializes an optimized connection pool for MySQL 8+ [UltimatePOS V7.0 Technical Due Diligence & Architecture Document].
func NewMySQLConnection(cfg *config.Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %w", err)
	}

	// ⚡ SQL Performance Engineering Settings (pooling)
	db.SetMaxOpenConns(50)                  // එකවර විවෘතව තැබිය හැකි උපරිම connections ගණන
	db.SetMaxIdleConns(25)                  // නිකරුණේ (idle) තැබිය හැකි උපරිම connections ගණන
	db.SetConnMaxLifetime(5 * time.Minute)  // Connection එකක් නැවත භාවිත කළ හැකි උපරිම කාලය
	db.SetConnMaxIdleTime(3 * time.Minute)  // Idle connection එකක් වසා දැමීමට පෙර තබන කාලය

	// පද්ධතියට සැබවින්ම සම්බන්ධ විය හැකිදැයි පරීක්ෂා කිරීම (Ping)
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("database connection test failed: %w", err)
	}

	return db, nil
}