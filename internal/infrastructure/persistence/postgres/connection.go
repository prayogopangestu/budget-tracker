package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"backend-budget-tracker/internal/infrastructure/config"
	"backend-budget-tracker/internal/infrastructure/logger"
	_ "github.com/lib/pq"
)

// NewConnection creates a new PostgreSQL connection
func NewConnection(cfg *config.DatabaseConfig, log *logger.Logger) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.GetDSN())
	if err != nil {
		return nil, fmt.Errorf("error opening database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error pinging database: %w", err)
	}

	log.Info("Database connection established", "host", cfg.Host, "port", cfg.Port, "dbname", cfg.DBName)

	return db, nil
}
