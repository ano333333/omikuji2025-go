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
	Advice  string `json:"advice"`
}

// ProcessReservation processes a reservation by generating Ollama chat response
// and updating the reservation record in a transaction.
//
// Parameters:
//   - ctx: Context for cancellation and timeout
//   - client: Ollama client interface
//   - repo: Database repository
//   - reservation: Reservation record to process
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
	// 1. Verify reservation status is "waiting"
	if reservation.Status != "waiting" {
		return fmt.Errorf("reservation status must be 'waiting', got '%s'", reservation.Status)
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

	// Update status to "generating" before calling Ollama
	reservation.Status = "generating"
	if err := repo.Update(ctx, reservation); err != nil {
		return fmt.Errorf("failed to update status to generating: %w", err)
	}

	// 4. Send request to Ollama
	chatReq := ollama.ChatRequest{
		Model:    "llama3.2:latest",
		Messages: messages,
		Stream:   false,
	}

	chatResp, err := client.Chat(ctx, chatReq)
	if err != nil {
		// Update reservation with error status
		return updateReservationWithError(ctx, repo, reservation, fmt.Sprintf("Ollama chat failed: %v", err))
	}

	// Parse Ollama response as JSON
	var result OmikujiResult
	if err := json.Unmarshal([]byte(chatResp.Message.Content), &result); err != nil {
		return updateReservationWithError(ctx, repo, reservation, fmt.Sprintf("Failed to parse Ollama response: %v", err))
	}

	// 4. Update reservation in transaction
	tx, err := repo.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() // Rollback if not committed

	// Update reservation with success
	now := time.Now()
	reservation.Status = "completed"
	reservation.Fortune = &result.Fortune
	reservation.Message = &result.Message
	reservation.Advice = &result.Advice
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
