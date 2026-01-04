package database

import (
	"context"
	"time"
)

// Reservation represents a fortune-telling reservation record
type Reservation struct {
	ID           int64
	UUID         string
	UserInput    string
	Status       string
	Fortune      *string
	Message      *string
	Face         *int64
	ErrorMessage *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	CompletedAt  *time.Time
	LastGetAt    *time.Time
	ClientIP     *string
}

// Repository defines the interface for database operations
type Repository interface {
	// Create inserts a new reservation record
	Create(ctx context.Context, reservation *Reservation) error

	// GetByUUID retrieves a reservation by its UUID
	GetByUUID(ctx context.Context, uuid string) (*Reservation, error)

	// GetByStatus retrieves reservations filtered by status
	GetByStatus(ctx context.Context, status string) ([]*Reservation, error)

	// Update updates an existing reservation record
	Update(ctx context.Context, reservation *Reservation) error

	// UpdateStatus updates only the status of a reservation
	UpdateStatus(ctx context.Context, uuid string, status string) error

	// Delete removes a reservation by UUID
	Delete(ctx context.Context, uuid string) error

	// DeleteOldCompleted removes completed reservations older than the specified duration
	DeleteOldCompleted(ctx context.Context, before time.Time) (int64, error)

	// GetQueuePosition calculates the queue position for a reservation
	// Returns the number of reservations with earlier created_at that are waiting or generating
	GetQueuePosition(ctx context.Context, reservation *Reservation) (int, error)

	// CountPendingByIP counts reservations with status 'waiting' or 'generating' for a specific client IP
	// Returns 0 if clientIP is empty or NULL
	CountPendingByIP(ctx context.Context, clientIP string) (int, error)

	// TryStartProcessing atomically updates status from 'waiting' to 'generating'
	// Returns true if the update was successful (this request won the race)
	TryStartProcessing(ctx context.Context, uuid string) (bool, error)

	// DeleteStaleWaiting removes waiting reservations that haven't been polled recently
	// Deletes reservations where status='waiting' AND either:
	//   - last_get_at exists and is older than staleDuration, OR
	//   - last_get_at is NULL and created_at is older than staleDuration
	// Returns the number of deleted reservations
	DeleteStaleWaiting(ctx context.Context, staleDuration time.Duration) (int64, error)

	// UpdateLastGetAt updates the last_get_at timestamp for a reservation
	// Only updates if current status is 'waiting'
	UpdateLastGetAt(ctx context.Context, uuid string, timestamp time.Time) error

	// GetOldestWaiting retrieves the oldest waiting reservation
	// Returns nil if no waiting reservations exist
	GetOldestWaiting(ctx context.Context) (*Reservation, error)

	// UpdateStaleWaitingToCanceled updates waiting reservations to canceled status
	// Cancels reservations where status='waiting' AND either:
	//   - last_get_at exists and is older than staleDuration, OR
	//   - last_get_at is NULL and created_at is older than staleDuration
	// Returns the number of updated reservations
	UpdateStaleWaitingToCanceled(ctx context.Context, staleDuration time.Duration) (int64, error)

	// BeginTx starts a new transaction and returns a transactional repository
	BeginTx(ctx context.Context) (TxRepository, error)

	// Close closes the database connection
	Close() error
}

// TxRepository defines the interface for transactional database operations
type TxRepository interface {
	// Update updates an existing reservation record within a transaction
	Update(ctx context.Context, reservation *Reservation) error

	// Commit commits the transaction
	Commit() error

	// Rollback rolls back the transaction
	Rollback() error
}
