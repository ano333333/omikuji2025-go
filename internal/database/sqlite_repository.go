package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// SQLiteRepository implements Repository interface for SQLite database
type SQLiteRepository struct {
	db *sql.DB
}

// ExecuteSchema executes a schema SQL statement (for testing purposes)
func (r *SQLiteRepository) ExecuteSchema(ctx context.Context, schema string) error {
	_, err := r.db.ExecContext(ctx, schema)
	return err
}

// NewSQLiteRepository creates a new SQLite repository with the specified database name
func NewSQLiteRepository(dbName string) (*SQLiteRepository, error) {
	db, err := sql.Open("sqlite", dbName)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Verify the connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &SQLiteRepository{
		db: db,
	}, nil
}

// Create inserts a new reservation record
func (r *SQLiteRepository) Create(ctx context.Context, reservation *Reservation) error {
	query := `
		INSERT INTO reservations (uuid, status, created_at, updated_at, user_input, client_ip)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(ctx, query,
		reservation.UUID,
		reservation.Status,
		reservation.CreatedAt,
		reservation.UpdatedAt,
		reservation.UserInput,
		reservation.ClientIP,
	)
	if err != nil {
		return fmt.Errorf("failed to create reservation: %w", err)
	}

	return nil
}

// GetByUUID retrieves a reservation by its UUID
func (r *SQLiteRepository) GetByUUID(ctx context.Context, uuid string) (*Reservation, error) {
	query := `
		SELECT id, uuid, user_input, status, fortune, message, face, error_message,
		       created_at, updated_at, completed_at, last_get_at, client_ip
		FROM reservations
		WHERE uuid = ?
	`

	reservation := &Reservation{}
	err := r.db.QueryRowContext(ctx, query, uuid).Scan(
		&reservation.ID,
		&reservation.UUID,
		&reservation.UserInput,
		&reservation.Status,
		&reservation.Fortune,
		&reservation.Message,
		&reservation.Face,
		&reservation.ErrorMessage,
		&reservation.CreatedAt,
		&reservation.UpdatedAt,
		&reservation.CompletedAt,
		&reservation.LastGetAt,
		&reservation.ClientIP,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get reservation: %w", err)
	}

	return reservation, nil
}

// GetByStatus retrieves reservations filtered by status
func (r *SQLiteRepository) GetByStatus(ctx context.Context, status string) ([]*Reservation, error) {
	// TODO: Implement GetByStatus
	return nil, nil
}

// Update updates an existing reservation record
func (r *SQLiteRepository) Update(ctx context.Context, reservation *Reservation) error {
	query := `
		UPDATE reservations
		SET status = ?,
		    fortune = ?,
		    message = ?,
		    face = ?,
		    error_message = ?,
		    completed_at = ?
		WHERE uuid = ?
	`

	_, err := r.db.ExecContext(ctx, query,
		reservation.Status,
		reservation.Fortune,
		reservation.Message,
		reservation.Face,
		reservation.ErrorMessage,
		reservation.CompletedAt,
		reservation.UUID,
	)
	if err != nil {
		return fmt.Errorf("failed to update reservation: %w", err)
	}

	return nil
}

// UpdateStatus updates only the status of a reservation
func (r *SQLiteRepository) UpdateStatus(ctx context.Context, uuid string, status string) error {
	// TODO: Implement UpdateStatus
	return nil
}

// Delete removes a reservation by UUID
func (r *SQLiteRepository) Delete(ctx context.Context, uuid string) error {
	// TODO: Implement Delete
	return nil
}

// DeleteOldCompleted removes completed reservations older than the specified duration
func (r *SQLiteRepository) DeleteOldCompleted(ctx context.Context, before time.Time) (int64, error) {
	// TODO: Implement DeleteOldCompleted
	return 0, nil
}

// DeleteStaleWaiting removes waiting reservations that haven't been polled recently
func (r *SQLiteRepository) DeleteStaleWaiting(ctx context.Context, staleDuration time.Duration) (int64, error) {
	query := `
		DELETE FROM reservations
		WHERE status = 'waiting'
		  AND (
		    (last_get_at IS NOT NULL AND last_get_at < datetime('now', '-' || ? || ' seconds'))
		    OR
		    (last_get_at IS NULL AND created_at < datetime('now', '-' || ? || ' seconds'))
		  )
	`

	seconds := int64(staleDuration.Seconds())
	result, err := r.db.ExecContext(ctx, query, seconds, seconds)
	if err != nil {
		return 0, fmt.Errorf("failed to delete stale waiting reservations: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return rowsAffected, nil
}

// GetOldestWaiting retrieves the oldest waiting reservation
func (r *SQLiteRepository) GetOldestWaiting(ctx context.Context) (*Reservation, error) {
	query := `
		SELECT id, uuid, user_input, status, fortune, message, face, error_message,
		       created_at, updated_at, completed_at, last_get_at, client_ip
		FROM reservations
		WHERE status = 'waiting'
		ORDER BY created_at ASC
		LIMIT 1
	`

	reservation := &Reservation{}
	err := r.db.QueryRowContext(ctx, query).Scan(
		&reservation.ID,
		&reservation.UUID,
		&reservation.UserInput,
		&reservation.Status,
		&reservation.Fortune,
		&reservation.Message,
		&reservation.Face,
		&reservation.ErrorMessage,
		&reservation.CreatedAt,
		&reservation.UpdatedAt,
		&reservation.CompletedAt,
		&reservation.LastGetAt,
		&reservation.ClientIP,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get oldest waiting reservation: %w", err)
	}

	return reservation, nil
}

// UpdateStaleWaitingToCanceled updates waiting reservations to canceled status
func (r *SQLiteRepository) UpdateStaleWaitingToCanceled(ctx context.Context, staleDuration time.Duration) (int64, error) {
	query := `
		UPDATE reservations
		SET status = 'canceled'
		WHERE status = 'waiting'
		  AND (
		    (last_get_at IS NOT NULL AND last_get_at < datetime('now', '-' || ? || ' seconds'))
		    OR
		    (last_get_at IS NULL AND created_at < datetime('now', '-' || ? || ' seconds'))
		  )
	`

	seconds := int64(staleDuration.Seconds())
	result, err := r.db.ExecContext(ctx, query, seconds, seconds)
	if err != nil {
		return 0, fmt.Errorf("failed to update stale waiting reservations to canceled: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return rowsAffected, nil
}

// UpdateLastGetAt updates the last_get_at timestamp for a reservation
func (r *SQLiteRepository) UpdateLastGetAt(ctx context.Context, uuid string, timestamp time.Time) error {
	query := `
		UPDATE reservations
		SET last_get_at = ?
		WHERE uuid = ? AND status = 'waiting'
	`

	_, err := r.db.ExecContext(ctx, query, timestamp, uuid)
	if err != nil {
		return fmt.Errorf("failed to update last_get_at: %w", err)
	}

	return nil
}

// GetQueuePosition calculates the queue position for a reservation
func (r *SQLiteRepository) GetQueuePosition(ctx context.Context, reservation *Reservation) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM reservations
		WHERE created_at < ?
		  AND (status = 'waiting' OR status = 'generating')
	`

	var count int
	err := r.db.QueryRowContext(ctx, query, reservation.CreatedAt).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get queue position: %w", err)
	}

	return count, nil
}

// CountPendingByIP counts reservations with status 'waiting' or 'generating' for a specific client IP
func (r *SQLiteRepository) CountPendingByIP(ctx context.Context, clientIP string) (int, error) {
	if clientIP == "" {
		return 0, nil
	}

	query := `
		SELECT COUNT(*)
		FROM reservations
		WHERE client_ip = ? AND (status = 'waiting' OR status = 'generating')
	`

	var count int
	err := r.db.QueryRowContext(ctx, query, clientIP).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count pending reservations by IP: %w", err)
	}

	return count, nil
}

// TryStartProcessing atomically updates status from 'waiting' to 'generating'
func (r *SQLiteRepository) TryStartProcessing(ctx context.Context, uuid string) (bool, error) {
	query := `
		UPDATE reservations
		SET status = 'generating'
		WHERE uuid = ? AND status = 'waiting'
	`

	result, err := r.db.ExecContext(ctx, query, uuid)
	if err != nil {
		return false, fmt.Errorf("failed to update status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return rowsAffected == 1, nil
}

// BeginTx starts a new transaction and returns a transactional repository
func (r *SQLiteRepository) BeginTx(ctx context.Context) (TxRepository, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}

	return &SQLiteTxRepository{
		tx: tx,
	}, nil
}

// Close closes the database connection
func (r *SQLiteRepository) Close() error {
	if r.db != nil {
		return r.db.Close()
	}
	return nil
}

// SQLiteTxRepository implements TxRepository interface for SQLite transactions
type SQLiteTxRepository struct {
	tx *sql.Tx
}

// Update updates an existing reservation record within a transaction
func (r *SQLiteTxRepository) Update(ctx context.Context, reservation *Reservation) error {
	query := `
		UPDATE reservations
		SET status = ?,
		    fortune = ?,
		    message = ?,
		    face = ?,
		    error_message = ?,
		    completed_at = ?
		WHERE uuid = ?
	`

	_, err := r.tx.ExecContext(ctx, query,
		reservation.Status,
		reservation.Fortune,
		reservation.Message,
		reservation.Face,
		reservation.ErrorMessage,
		reservation.CompletedAt,
		reservation.UUID,
	)
	if err != nil {
		return fmt.Errorf("failed to update reservation: %w", err)
	}

	return nil
}

// Commit commits the transaction
func (r *SQLiteTxRepository) Commit() error {
	if err := r.tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

// Rollback rolls back the transaction
func (r *SQLiteTxRepository) Rollback() error {
	if err := r.tx.Rollback(); err != nil {
		return fmt.Errorf("failed to rollback transaction: %w", err)
	}
	return nil
}
