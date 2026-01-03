package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

/*
SetupTestDB creates an in-memory SQLite database for testing and applies all migrations.

This function:
- Creates a new in-memory SQLite database (:memory:)
- Applies all migration files from db/migrations/ in order
- Registers cleanup via t.Cleanup() to close the database connection
- Returns the repository instance and a cleanup function

Usage:
	repo, cleanup := SetupTestDB(t)
	defer cleanup()

Each test gets its own isolated database instance, enabling parallel test execution.
*/
func SetupTestDB(t *testing.T) (*SQLiteRepository, func()) {
	t.Helper()

	// Create in-memory database
	repo, err := NewSQLiteRepository(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Apply all migrations
	if err := runMigrations(repo); err != nil {
		repo.Close()
		t.Fatalf("Failed to run migrations: %v", err)
	}

	cleanup := func() {
		repo.Close()
	}

	t.Cleanup(cleanup)

	return repo, cleanup
}

/*
runMigrations applies all migration files from db/migrations/ in order.

Migration files are executed in lexicographical order (001, 002, 003, ...).
*/
func runMigrations(repo *SQLiteRepository) error {
	projectRoot, err := findProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to find project root: %w", err)
	}

	migrationsDir := filepath.Join(projectRoot, "db", "migrations")

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	// Sort migration files to ensure correct order
	var migrationFiles []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".sql" {
			migrationFiles = append(migrationFiles, entry.Name())
		}
	}
	sort.Strings(migrationFiles)

	ctx := context.Background()
	for _, filename := range migrationFiles {
		filePath := filepath.Join(migrationsDir, filename)
		content, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to read migration %s: %w", filename, err)
		}

		if _, err := repo.db.ExecContext(ctx, string(content)); err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", filename, err)
		}
	}

	return nil
}

/*
findProjectRoot searches upward from the current directory to find the project root.

The project root is identified by the presence of go.mod file.
*/
func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		goModPath := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(goModPath); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("project root not found (no go.mod)")
		}
		dir = parent
	}
}
