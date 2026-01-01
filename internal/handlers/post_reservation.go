package handlers

import (
	"context"
	"time"

	"github.com/ano3/omikuji2025-go/internal/database"
	apperrors "github.com/ano3/omikuji2025-go/internal/errors"
	"github.com/google/uuid"
)

// PostReservationRequest represents the request for creating a reservation
type PostReservationRequest struct {
	// Empty for now - future expansion for user input
}

// PostReservationResponse represents the response for creating a reservation
type PostReservationResponse struct {
	UUID string `json:"uuid"`
}

// PostReservation handles POST /api/reservation requests
//
// This function:
// 1. Generates a new UUID v4
// 2. Creates a new reservation record with status "waiting"
// 3. Returns the UUID to the client
//
// Parameters:
//   - ctx: Request context
//   - repo: Database repository
//
// Returns:
//   - *PostReservationResponse: Response object containing UUID on success
//   - error: HTTPError on failure
func PostReservation(
	ctx context.Context,
	repo database.Repository,
) (*PostReservationResponse, error) {
	// Generate UUID v4
	generatedUUID := uuid.New().String()

	// Create reservation record
	now := time.Now()
	reservation := &database.Reservation{
		UUID:      generatedUUID,
		Status:    "waiting",
		CreatedAt: now,
		UpdatedAt: now,
		// All pointer fields (Fortune, Message, Advice, ErrorMessage, CompletedAt) are nil by default
	}

	// Persist to database
	if err := repo.Create(ctx, reservation); err != nil {
		return nil, apperrors.InternalServerError("予約の作成に失敗しました", err)
	}

	// Return UUID
	return &PostReservationResponse{
		UUID: generatedUUID,
	}, nil
}
