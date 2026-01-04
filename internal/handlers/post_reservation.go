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
// 2. Checks rate limit for client IP
// 3. Generates a new UUID v4
// 4. Creates a new reservation record with status "waiting", user_input, and client_ip
// 5. Returns the UUID to the client
//
// Parameters:
//   - ctx: Request context
//   - repo: Database repository
//   - req: Request containing user_input
//   - clientIP: Client IP address for rate limiting
//
// Returns:
//   - *PostReservationResponse: Response object containing UUID on success
//   - error: HTTPError on failure
func PostReservation(
	ctx context.Context,
	repo database.Repository,
	req *PostReservationRequest,
	clientIP string,
) (*PostReservationResponse, error) {
	// Validate user input
	if err := validateUserInput(req.UserInput); err != nil {
		return nil, err
	}

	// Rate limiting: check if client has too many pending reservations
	if clientIP != "" {
		pendingCount, err := repo.CountPendingByIP(ctx, clientIP)
		if err != nil {
			return nil, apperrors.InternalServerError("レート制限の確認に失敗しました", err)
		}

		if pendingCount >= 2 {
			return nil, apperrors.TooManyRequests("同時に予約できるのは2件までです。既存の予約が完了してから再度お試しください")
		}
	}

	// Generate UUID v4
	generatedUUID := uuid.New().String()

	// Create reservation record
	now := time.Now()
	var clientIPPtr *string
	if clientIP != "" {
		clientIPPtr = &clientIP
	}

	reservation := &database.Reservation{
		UUID:      generatedUUID,
		UserInput: req.UserInput,
		Status:    "waiting",
		CreatedAt: now,
		UpdatedAt: now,
		ClientIP:  clientIPPtr,
		// All pointer fields (Fortune, Message, Face, ErrorMessage, CompletedAt, LastGetAt) are nil by default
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
