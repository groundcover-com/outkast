package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	*sql.DB
}

func Connect(databasePath string) (*DB, error) {
	db, err := sql.Open("sqlite3", databasePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Enable foreign keys for SQLite
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{db}, nil
}

func (db *DB) RunMigrations() error {
	// Create migrations tracking table if it doesn't exist
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Try multiple paths for migrations directory (Docker vs local dev)
	migrationDirs := []string{
		"migrations",                // Docker path
		"internal/db/migrations",    // Local dev path
		"../internal/db/migrations", // Alternative local path
	}

	var migrationsDir string
	for _, dir := range migrationDirs {
		if _, err := os.Stat(dir); err == nil {
			migrationsDir = dir
			break
		}
	}

	if migrationsDir == "" {
		return fmt.Errorf("failed to find migrations directory, tried: %v", migrationDirs)
	}

	// Find all .sql migration files
	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.sql"))
	if err != nil {
		return fmt.Errorf("failed to glob migration files: %w", err)
	}

	// Sort files to ensure they run in order
	sort.Strings(files)

	for _, file := range files {
		version := strings.TrimSuffix(filepath.Base(file), ".sql")

		// Check if migration has already been applied
		var exists int
		err := db.QueryRow("SELECT 1 FROM schema_migrations WHERE version = ?", version).Scan(&exists)
		if err == nil {
			// Migration already applied, skip
			continue
		}
		if err != sql.ErrNoRows {
			return fmt.Errorf("failed to check migration status for %s: %w", version, err)
		}

		// Read and execute migration
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read migration %s: %w", file, err)
		}

		// Execute migration - handle graceful errors
		if _, err := db.Exec(string(content)); err != nil {
			// Check for known graceful errors that we can ignore
			errStr := err.Error()
			if strings.Contains(errStr, "duplicate column name") {
				// Column already exists - this is fine, continue
				fmt.Printf("Migration %s: column already exists, skipping\n", version)
			} else if strings.Contains(errStr, "table") && strings.Contains(errStr, "already exists") {
				// Table already exists - this is fine, continue
				fmt.Printf("Migration %s: table already exists, skipping\n", version)
			} else {
				return fmt.Errorf("failed to execute migration %s: %w", file, err)
			}
		}

		// Record migration as applied
		if _, err := db.Exec("INSERT INTO schema_migrations (version) VALUES (?)", version); err != nil {
			return fmt.Errorf("failed to record migration %s: %w", version, err)
		}

		fmt.Printf("Applied migration: %s\n", version)
	}

	return nil
}

func (db *DB) Close() error {
	return db.DB.Close()
}
