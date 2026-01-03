package worker

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ano3/omikuji2025-go/internal/database"
	"github.com/ano3/omikuji2025-go/internal/ollama"
)

func setupTestWorker(t *testing.T) (*Worker, database.Repository, func()) {
	t.Helper()

	sqliteRepo, cleanup := database.SetupTestDB(t)

	ollamaClient := ollama.NewClient()
	worker := NewWorker(sqliteRepo, ollamaClient, "../../templates/omikuji_prompt.json")

	return worker, sqliteRepo, cleanup
}

func createReservation(t *testing.T, repo database.Repository, uuid string, status string, createdAt time.Time, lastGetAt *time.Time) {
	t.Helper()

	ctx := context.Background()
	reservation := &database.Reservation{
		UUID:      uuid,
		UserInput: "test input",
		Status:    status,
		CreatedAt: createdAt.UTC(),
		UpdatedAt: createdAt.UTC(),
		LastGetAt: lastGetAt,
	}

	if err := repo.Create(ctx, reservation); err != nil {
		t.Fatalf("Failed to create test reservation: %v", err)
	}
}

/*
検証項目:
- staleな予約がcanceledステータスに更新されること
- UpdateStaleWaitingToCanceledが呼ばれること
*/
func TestWorker_tick_CancelsStaleReservations(t *testing.T) {
	worker, repo, cleanup := setupTestWorker(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now()

	staleTime := now.Add(-2 * time.Minute).UTC()
	createReservation(t, repo, "uuid-stale", "waiting", now.Add(-10*time.Minute), nil)

	if err := repo.UpdateLastGetAt(ctx, "uuid-stale", staleTime); err != nil {
		t.Fatalf("Failed to update last_get_at: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	worker.tick(ctx)

	reservation, err := repo.GetByUUID(ctx, "uuid-stale")
	if err != nil {
		t.Fatalf("Failed to get reservation: %v", err)
	}

	if reservation.Status != "canceled" {
		t.Errorf("Expected status 'canceled', got '%s'", reservation.Status)
	}
}

/*
検証項目:
- waitingの予約がある場合、最も古い予約が処理されること
- GetOldestWaitingが呼ばれること
- TryStartProcessingが呼ばれること
*/
func TestWorker_tick_ProcessesOldestWaiting(t *testing.T) {
	if os.Getenv("ENVIRONMENT") != "test" {
		t.Skip("Skipping test that requires ENVIRONMENT=test")
	}

	worker, repo, cleanup := setupTestWorker(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now()

	createReservation(t, repo, "uuid-1", "waiting", now.Add(-3*time.Minute), nil)
	createReservation(t, repo, "uuid-2", "waiting", now.Add(-5*time.Minute), nil)

	worker.tick(ctx)

	res1, _ := repo.GetByUUID(ctx, "uuid-1")
	res2, _ := repo.GetByUUID(ctx, "uuid-2")

	if res2.Status != "generating" && res2.Status != "completed" && res2.Status != "error" {
		t.Errorf("Expected uuid-2 to be processed (generating/completed/error), got '%s'", res2.Status)
	}

	if res1.Status != "waiting" {
		t.Errorf("Expected uuid-1 to remain waiting, got '%s'", res1.Status)
	}
}

/*
検証項目:
- waitingの予約がない場合、何も処理されないこと
- エラーが発生しないこと
*/
func TestWorker_tick_NoOpWhenQueueEmpty(t *testing.T) {
	worker, repo, cleanup := setupTestWorker(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now()

	createReservation(t, repo, "uuid-completed", "completed", now.Add(-5*time.Minute), nil)
	createReservation(t, repo, "uuid-generating", "generating", now.Add(-3*time.Minute), nil)

	worker.tick(ctx)

	completed, _ := repo.GetByUUID(ctx, "uuid-completed")
	generating, _ := repo.GetByUUID(ctx, "uuid-generating")

	if completed.Status != "completed" {
		t.Errorf("Expected completed to remain completed, got '%s'", completed.Status)
	}

	if generating.Status != "generating" {
		t.Errorf("Expected generating to remain generating, got '%s'", generating.Status)
	}
}
