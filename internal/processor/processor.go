package processor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/ano3/omikuji2025-go/internal/database"
	"github.com/ano3/omikuji2025-go/internal/ollama"
)

// OmikujiResult represents the parsed result from Ollama response
type OmikujiResult struct {
	Fortune string `json:"fortune"`
	Message string `json:"message"`
	Face    int64  `json:"face"`
}

// ProcessReservation processes a reservation by generating Ollama chat response
// and updating the reservation record in a transaction.
//
// NOTE: The reservation status must already be 'generating' before calling this function.
// Use TryStartProcessing to atomically transition from 'waiting' to 'generating'.
//
// Parameters:
//   - ctx: Context for cancellation and timeout
//   - client: Ollama client interface
//   - repo: Database repository
//   - reservation: Reservation record to process (must have status = 'generating')
//   - templatePath: Path to the message template JSON file
//   - userMessage: Optional user input message (appended as user role)
//
// Returns an error if any step fails.
func ProcessReservation(
	ctx context.Context,
	client ollama.Client,
	repo database.Repository,
	reservation *database.Reservation,
	templatePath string,
	userMessage string,
) error {
	// 1. Verify reservation status is "generating"
	if reservation.Status != "generating" {
		return fmt.Errorf("reservation status must be 'generating', got '%s'", reservation.Status)
	}

	// 2. Read and parse template JSON file
	templateContent, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("failed to read template file: %w", err)
	}

	var messages []ollama.Message
	if err := json.Unmarshal(templateContent, &messages); err != nil {
		return fmt.Errorf("failed to parse template JSON: %w", err)
	}

	// 3. Append user message if provided
	if userMessage != "" {
		messages = append(messages, ollama.Message{
			Role:    "user",
			Content: userMessage,
		})
	}

	// 4. Send request to Ollama with retry logic for parse/validation errors
	const maxRetries = 3
	var result OmikujiResult
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		chatReq := ollama.ChatRequest{
			Model:    "gpt-oss:20b",
			Messages: messages,
			Stream:   false,
		}

		chatResp, err := client.Chat(ctx, chatReq)
		if err != nil {
			// Ollama API error - don't retry, fail immediately
			return updateReservationWithError(ctx, repo, reservation,
				fmt.Sprintf("Ollama chat failed: %v", err))
		}

		// Parse JSON response
		if err := json.Unmarshal([]byte(chatResp.Message.Content), &result); err != nil {
			lastErr = fmt.Errorf("parse error (attempt %d/%d): %v", attempt, maxRetries, err)
			if attempt < maxRetries {
				continue
			}
			return updateReservationWithError(ctx, repo, reservation, lastErr.Error())
		}

		// Validate face range (0-5)
		if result.Face < 0 || result.Face > 5 {
			lastErr = fmt.Errorf("invalid face value %d (attempt %d/%d): must be 0-5",
				result.Face, attempt, maxRetries)
			if attempt < maxRetries {
				continue
			}
			return updateReservationWithError(ctx, repo, reservation, lastErr.Error())
		}

		// Success - break out of retry loop
		break
	}

	// 5. Update reservation in transaction
	tx, err := repo.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	now := time.Now()
	reservation.Status = "completed"
	reservation.Fortune = &result.Fortune
	reservation.Message = &result.Message
	reservation.Face = &result.Face
	reservation.CompletedAt = &now

	if err := tx.Update(ctx, reservation); err != nil {
		return fmt.Errorf("failed to update reservation: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// updateReservationWithError updates the reservation with error status
func updateReservationWithError(ctx context.Context, repo database.Repository, reservation *database.Reservation, errorMsg string) error {
	tx, err := repo.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction for error update: %w", err)
	}
	defer tx.Rollback()

	reservation.Status = "error"
	reservation.ErrorMessage = &errorMsg

	if err := tx.Update(ctx, reservation); err != nil {
		return fmt.Errorf("failed to update reservation with error: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit error update: %w", err)
	}

	return fmt.Errorf("%s", errorMsg)
}
