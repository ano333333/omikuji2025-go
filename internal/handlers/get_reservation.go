package handlers

import (
	"context"
	"time"

	"github.com/ano3/omikuji2025-go/internal/database"
	apperrors "github.com/ano3/omikuji2025-go/internal/errors"
	"github.com/ano3/omikuji2025-go/internal/ollama"
	"github.com/ano3/omikuji2025-go/internal/processor"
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
	Advice    string `json:"advice"`
	CreatedAt string `json:"created_at"`
}

// GetReservation handles GET /reservation/:uuid requests
//
// This function:
// 1. Retrieves the reservation by UUID
// 2. Calculates queue position if status is "waiting"
// 3. Atomically starts processing if queue position is 0 and status is "waiting"
// 4. Returns appropriate response based on status
//
// Parameters:
//   - ctx: Request context
//   - ollamaClient: Ollama client interface
//   - repo: Database repository
//   - req: Request containing UUID
//   - templatePath: Path to the Ollama prompt template
//
// Returns:
//   - *GetReservationResponse: Response object on success
//   - error: HTTPError on failure
func GetReservation(
	ctx context.Context,
	ollamaClient ollama.Client,
	repo database.Repository,
	req *GetReservationRequest,
	templatePath string,
) (*GetReservationResponse, error) {
	// 1. Cleanup stale waiting reservations FIRST
	staleDuration := 10 * time.Second
	_, err := repo.DeleteStaleWaiting(ctx, staleDuration)
	if err != nil {
		// Log error but don't fail the request (best-effort cleanup)
	}

	// 2. Retrieve reservation by UUID
	reservation, err := repo.GetByUUID(ctx, req.UUID)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to retrieve reservation", err)
	}
	if reservation == nil {
		return nil, apperrors.NotFound("Reservation not found")
	}

	// 3. Update last_get_at timestamp if status is 'waiting'
	if reservation.Status == "waiting" {
		now := time.Now()
		if err := repo.UpdateLastGetAt(ctx, req.UUID, now); err != nil {
			// Log error but continue (best-effort)
		}
		reservation.LastGetAt = &now
	}

	// 4. Handle based on status
	switch reservation.Status {
	case "waiting":
		return handleWaitingStatus(ctx, ollamaClient, repo, reservation, templatePath)

	case "generating":
		return &GetReservationResponse{
			Status: "generating",
		}, nil

	case "completed":
		return handleCompletedStatus(reservation)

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
	ollamaClient ollama.Client,
	repo database.Repository,
	reservation *database.Reservation,
	templatePath string,
) (*GetReservationResponse, error) {
	// Calculate queue position
	queuePosition, err := repo.GetQueuePosition(ctx, reservation)
	if err != nil {
		return nil, apperrors.InternalServerError("Failed to calculate queue position", err)
	}

	// If queue position is 0, try to start processing
	if queuePosition == 0 {
		started, err := repo.TryStartProcessing(ctx, reservation.UUID)
		if err != nil {
			return nil, apperrors.InternalServerError("Failed to start processing", err)
		}

		if started {
			// Successfully claimed the processing right, start goroutine
			reservation.Status = "generating"
			go func() {
				// Use background context to avoid cancellation when HTTP request completes
				bgCtx := context.Background()
				if err := processor.ProcessReservation(
					bgCtx,
					ollamaClient,
					repo,
					reservation,
					templatePath,
					reservation.UserInput,
				); err != nil {
					// Error is already logged in ProcessReservation
					// and the reservation status is updated to "error"
				}
			}()

			// Return "generating" status immediately
			return &GetReservationResponse{
				Status: "generating",
			}, nil
		}

		// Another request won the race, return "generating" status
		// (the other request has already updated the status)
		return &GetReservationResponse{
			Status: "generating",
		}, nil
	}

	// Still waiting in queue
	return &GetReservationResponse{
		Status:        "waiting",
		QueuePosition: &queuePosition,
	}, nil
}

// handleCompletedStatus handles reservations with "completed" status
func handleCompletedStatus(reservation *database.Reservation) (*GetReservationResponse, error) {
	if reservation.Fortune == nil || reservation.Message == nil || reservation.Advice == nil {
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
			Advice:    *reservation.Advice,
			CreatedAt: createdAt,
		},
	}, nil
}
