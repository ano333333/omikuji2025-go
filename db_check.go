package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

// TestDBConnection verifies SQLite connection and basic operations
func TestDBConnection() error {
	// Open in-memory database for testing
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	// Verify connection
	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// Create test table
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS test_users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	if _, err := db.Exec(createTableSQL); err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	// Insert test data
	insertSQL := `INSERT INTO test_users (name) VALUES (?), (?), (?)`
	result, err := db.Exec(insertSQL, "Alice", "Bob", "Charlie")
	if err != nil {
		return fmt.Errorf("failed to insert data: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	fmt.Printf("✓ Inserted %d rows\n", rowsAffected)

	// Query data
	rows, err := db.Query("SELECT id, name, created_at FROM test_users ORDER BY id")
	if err != nil {
		return fmt.Errorf("failed to query data: %w", err)
	}
	defer rows.Close()

	fmt.Println("✓ Retrieved data:")
	for rows.Next() {
		var id int
		var name string
		var createdAt string
		if err := rows.Scan(&id, &name, &createdAt); err != nil {
			return fmt.Errorf("failed to scan row: %w", err)
		}
		fmt.Printf("  - ID: %d, Name: %s, Created: %s\n", id, name, createdAt)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("error iterating rows: %w", err)
	}

	// Test prepared statement
	stmt, err := db.Prepare("SELECT name FROM test_users WHERE id = ?")
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	var name string
	if err := stmt.QueryRow(2).Scan(&name); err != nil {
		return fmt.Errorf("failed to query with prepared statement: %w", err)
	}
	fmt.Printf("✓ Prepared statement test: User ID 2 is '%s'\n", name)

	fmt.Println("\n✓ All SQLite tests passed successfully!")
	return nil
}

func main() {
	log.Println("Starting SQLite connection test...")
	if err := TestDBConnection(); err != nil {
		log.Fatalf("Database test failed: %v", err)
	}
}
