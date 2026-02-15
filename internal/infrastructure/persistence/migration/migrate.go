package migration

import (
	"database/sql"
	"embed"
	"fmt"
	"sort"
	"strings"

	"github.com/jmoiron/sqlx"
)

//go:embed *.sql
var migrationsFS embed.FS

// Migrate runs all pending migrations
func Migrate(db *sqlx.DB) error {
	// Create migrations table if it doesn't exist
	if err := createMigrationsTable(db); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Get all migration files
	files, err := getMigrationFiles()
	if err != nil {
		return fmt.Errorf("failed to get migration files: %w", err)
	}

	// Get applied migrations
	applied, err := getAppliedMigrations(db)
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	// Run pending migrations
	for _, file := range files {
		if !isApplied(file, applied) {
			if err := runMigration(db, file); err != nil {
				return fmt.Errorf("failed to run migration %s: %w", file, err)
			}
			fmt.Printf("Migration %s applied successfully\n", file)
		}
	}

	return nil
}

// createMigrationsTable creates the migrations tracking table
func createMigrationsTable(db *sqlx.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id SERIAL PRIMARY KEY,
			version VARCHAR(255) NOT NULL UNIQUE,
			applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`
	_, err := db.Exec(query)
	return err
}

// getMigrationFiles returns all migration files sorted by name
func getMigrationFiles() ([]string, error) {
	var files []string

	entries, err := migrationsFS.ReadDir(".")
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			files = append(files, entry.Name())
		}
	}

	// Sort files to ensure they run in order
	sort.Strings(files)

	return files, nil
}

// getAppliedMigrations returns a list of applied migration versions
func getAppliedMigrations(db *sqlx.DB) (map[string]bool, error) {
	query := "SELECT version FROM schema_migrations"
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		applied[version] = true
	}

	return applied, nil
}

// isApplied checks if a migration has been applied
func isApplied(file string, applied map[string]bool) bool {
	return applied[file]
}

// runMigration executes a single migration file
func runMigration(db *sqlx.DB, file string) error {
	// Read migration file content
	content, err := migrationsFS.ReadFile(file)
	if err != nil {
		return err
	}

	// Start transaction
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Execute migration
	if _, err := tx.Exec(string(content)); err != nil {
		return err
	}

	// Record migration
	if err := recordMigration(tx, file); err != nil {
		return err
	}

	// Commit transaction
	return tx.Commit()
}

// recordMigration records a migration as applied
func recordMigration(tx *sql.Tx, file string) error {
	query := "INSERT INTO schema_migrations (version) VALUES ($1)"
	_, err := tx.Exec(query, file)
	return err
}

// RollbackTo rolls back to a specific migration version
func RollbackTo(db *sqlx.DB, version string) error {
	// Get all migration files
	files, err := getMigrationFiles()
	if err != nil {
		return fmt.Errorf("failed to get migration files: %w", err)
	}

	// Find the index of the target version
	targetIndex := -1
	for i, file := range files {
		if file == version {
			targetIndex = i
			break
		}
	}

	if targetIndex == -1 {
		return fmt.Errorf("migration version %s not found", version)
	}

	// Get applied migrations
	applied, err := getAppliedMigrations(db)
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	// Rollback migrations in reverse order
	for i := len(files) - 1; i > targetIndex; i-- {
		file := files[i]
		if applied[file] {
			// Check if there's a down migration
			downFile := strings.Replace(file, ".sql", ".down.sql", 1)
			if _, err := migrationsFS.ReadFile(downFile); err == nil {
				if err := runDownMigration(db, downFile); err != nil {
					return fmt.Errorf("failed to rollback migration %s: %w", file, err)
				}
				fmt.Printf("Migration %s rolled back successfully\n", file)
			} else {
				// No down migration available, just remove from tracking
				if err := removeMigrationRecord(db, file); err != nil {
					return fmt.Errorf("failed to remove migration record %s: %w", file, err)
				}
				fmt.Printf("Migration record %s removed (no down migration available)\n", file)
			}
		}
	}

	return nil
}

// runDownMigration executes a down migration file
func runDownMigration(db *sqlx.DB, file string) error {
	// Read migration file content
	content, err := migrationsFS.ReadFile(file)
	if err != nil {
		return err
	}

	// Start transaction
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Execute migration
	if _, err := tx.Exec(string(content)); err != nil {
		return err
	}

	// Remove migration record
	version := strings.Replace(file, ".down.sql", ".sql", 1)
	if err := removeMigrationRecordTx(tx, version); err != nil {
		return err
	}

	// Commit transaction
	return tx.Commit()
}

// removeMigrationRecord removes a migration from the tracking table
func removeMigrationRecord(db *sqlx.DB, version string) error {
	query := "DELETE FROM schema_migrations WHERE version = $1"
	_, err := db.Exec(query, version)
	return err
}

// removeMigrationRecordTx removes a migration from the tracking table within a transaction
func removeMigrationRecordTx(tx *sql.Tx, version string) error {
	query := "DELETE FROM schema_migrations WHERE version = $1"
	_, err := tx.Exec(query, version)
	return err
}

// Status returns the migration status
func Status(db *sqlx.DB) error {
	// Get all migration files
	files, err := getMigrationFiles()
	if err != nil {
		return fmt.Errorf("failed to get migration files: %w", err)
	}

	// Get applied migrations
	applied, err := getAppliedMigrations(db)
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	fmt.Println("Migration Status:")
	fmt.Println("================")
	for _, file := range files {
		status := "Pending"
		if applied[file] {
			status = "Applied"
		}
		fmt.Printf("%s: %s\n", file, status)
	}

	return nil
}

// Version returns the current migration version
func Version(db *sqlx.DB) (string, error) {
	query := "SELECT version FROM schema_migrations ORDER BY applied_at DESC LIMIT 1"
	var version string
	err := db.QueryRow(query).Scan(&version)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", err
	}
	return version, nil
}
