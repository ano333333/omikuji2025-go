package handlers

import (
	"context"
	"time"

	"github.com/ano3/omikuji2025-go/internal/database"
	apperrors "github.com/ano3/omikuji2025-go/internal/errors"
)

// GetReservationRequest represents the request for getting a reservation
type GetReservationRequest struct {
	UUID string
}

// GetReservationResponse represents the response for getting a reservation status
type GetReservationResponse struct {
	Status        string                  `json:"status"`
	QueuePosition *int                    `json:"queue_position,omitempty"`
	Result        *ReservationResult      `json:"result,omitempty"`
	Error         *string                 `json:"error,omitempty"`
}

// ReservationResult represents the completed reservation result
type ReservationResult struct {
	Fortune   string `json:"fortune"`
	Message   string `json:"message"`
	Face      int64  `json:"face"`
	CreatedAt string `json:"created_at"`
}

// GetReservation handles GET /reservation/:uuid requests
//
// This function:
// 1. Retrieves the reservation by UUID
// 2. Updates last_get_at timestamp for waiting reservations
// 3. Calculates queue position if status is "waiting"
// 4. Returns appropriate response based on status
//
// Parameters:
//   - ctx: Request context
//   - repo: Database repository
//   - req: Request containing UUID
//
// Returns:
//   - *GetReservationResponse: Response object on success
//   - error: HTTPError on failure
func GetReservation(
	ctx context.Context,
	repo database.Repository,
	req *GetReservationRequest,
) (*GetReservationResponse, error) {
	reservation, err := repo.GetByUUID(ctx, req.UUID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to retrieve reservation", err)
	}
	if reservation == nil {
		return nil, apperrors.NotFound("Reservation not found")
	}

	if reservation.Status == "waiting" {
		now := time.Now()
		if err := repo.UpdateLastGetAt(ctx, req.UUID, now); err != nil {
			// Log error but continue (best-effort)
		}
		reservation.LastGetAt = &now
	}

	switch reservation.Status {
	case "waiting":
		return handleWaitingStatus(ctx, repo, reservation)

	case "generating":
		return &GetReservationResponse{
			Status: "generating",
		}, nil

	case "completed":
		return handleCompletedStatus(reservation)

	case "canceled":
		return &GetReservationResponse{
			Status: "canceled",
		}, nil

	case "error":
		return &GetReservationResponse{
			Status: "error",
			Error:  reservation.ErrorMessage,
		}, nil

	default:
		return nil, apperrors.InternalServerError("Unknown reservation status", nil)
	}
}

// handleWaitingStatus handles reservations with "waiting" status
func handleWaitingStatus(
	ctx context.Context,
	repo database.Repository,
	reservation *database.Reservation,
) (*GetReservationResponse, error) {
	queuePosition, err := repo.GetQueuePosition(ctx, reservation)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to calculate queue position", err)
	}

	return &GetReservationResponse{
		Status:        "waiting",
		QueuePosition: &queuePosition,
	}, nil
}

// handleCompletedStatus handles reservations with "completed" status
func handleCompletedStatus(reservation *database.Reservation) (*GetReservationResponse, error) {
	if reservation.Fortune == nil || reservation.Message == nil || reservation.Face == nil {
		return nil, apperrors.InternalServerError("Completed reservation missing result fields", nil)
	}

	var createdAt string
	if reservation.CompletedAt != nil {
		createdAt = reservation.CompletedAt.Format(time.RFC3339)
	} else {
		// Fallback to created_at if completed_at is not set
		createdAt = reservation.CreatedAt.Format(time.RFC3339)
	}

	return &GetReservationResponse{
		Status: "completed",
		Result: &ReservationResult{
			Fortune:   *reservation.Fortune,
			Message:   *reservation.Message,
			Face:      *reservation.Face,
			CreatedAt: createdAt,
		},
	}, nil
}
