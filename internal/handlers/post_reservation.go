package handlers

import (
	"context"
	"time"
	"unicode/utf8"

	"github.com/ano3/omikuji2025-go/internal/database"
	apperrors "github.com/ano3/omikuji2025-go/internal/errors"
	"github.com/google/uuid"
)

// PostReservationRequest represents the request for creating a reservation
type PostReservationRequest struct {
	UserInput string `json:"user_input"`
}

// PostReservationResponse represents the response for creating a reservation
type PostReservationResponse struct {
	UUID string `json:"uuid"`
}

// validateUserInput validates the user_input field
func validateUserInput(userInput string) error {
	if userInput == "" {
		return apperrors.BadRequest("user_inputは空にできません")
	}

	charCount := utf8.RuneCountInString(userInput)
	if charCount > 64 {
		return apperrors.BadRequest("user_inputは64文字以内にしてください")
	}

	return nil
}

// PostReservation handles POST /api/reservation requests
//
// This function:
// 1. Validates user_input
// 2. Generates a new UUID v4
// 3. Creates a new reservation record with status "waiting" and user_input
// 4. Returns the UUID to the client
//
// Parameters:
//   - ctx: Request context
//   - repo: Database repository
//   - req: Request containing user_input
//
// Returns:
//   - *PostReservationResponse: Response object containing UUID on success
//   - error: HTTPError on failure
func PostReservation(
	ctx context.Context,
	repo database.Repository,
	req *PostReservationRequest,
) (*PostReservationResponse, error) {
	// Validate user input
	if err := validateUserInput(req.UserInput); err != nil {
		return nil, err
	}

	// Generate UUID v4
	generatedUUID := uuid.New().String()

	// Create reservation record
	now := time.Now()
	reservation := &database.Reservation{
		UUID:      generatedUUID,
		UserInput: req.UserInput,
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
