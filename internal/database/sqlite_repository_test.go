package database

import (
	"context"
	"testing"
	"time"
)

func setupTestDB(t *testing.T) (*SQLiteRepository, func()) {
	return SetupTestDB(t)
}

func createTestReservation(t *testing.T, repo *SQLiteRepository, uuid string, status string, createdAt time.Time, lastGetAt *time.Time) *Reservation {
	t.Helper()

	ctx := context.Background()
	reservation := &Reservation{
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

	return reservation
}

/*
検証項目:
- waiting状態の予約が複数ある場合
- created_atが最も古い予約が取得されること
- 他のステータスの予約は無視されること
*/
func TestGetOldestWaiting_ReturnsOldestByCreatedAt(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now()

	createTestReservation(t, repo, "uuid-1", "waiting", now.Add(-3*time.Minute), nil)
	createTestReservation(t, repo, "uuid-2", "waiting", now.Add(-5*time.Minute), nil)
	createTestReservation(t, repo, "uuid-3", "generating", now.Add(-10*time.Minute), nil)
	createTestReservation(t, repo, "uuid-4", "waiting", now.Add(-1*time.Minute), nil)

	oldest, err := repo.GetOldestWaiting(ctx)
	if err != nil {
		t.Fatalf("GetOldestWaiting failed: %v", err)
	}

	if oldest == nil {
		t.Fatal("Expected to get oldest reservation, got nil")
	}

	if oldest.UUID != "uuid-2" {
		t.Errorf("Expected uuid-2, got %s", oldest.UUID)
	}
}

/*
検証項目:
- waiting状態の予約が存在しない場合
- nilが返されること
- エラーが発生しないこと
*/
func TestGetOldestWaiting_ReturnsNilWhenNoWaiting(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now()

	createTestReservation(t, repo, "uuid-1", "completed", now.Add(-3*time.Minute), nil)
	createTestReservation(t, repo, "uuid-2", "generating", now.Add(-5*time.Minute), nil)

	oldest, err := repo.GetOldestWaiting(ctx)
	if err != nil {
		t.Fatalf("GetOldestWaiting failed: %v", err)
	}

	if oldest != nil {
		t.Errorf("Expected nil, got reservation with UUID %s", oldest.UUID)
	}
}

/*
検証項目:
- last_get_atが指定時間より古い予約がcanceledになること
- last_get_atが新しい予約は変更されないこと
- waiting以外のステータスは変更されないこと
*/
func TestUpdateStaleWaitingToCanceled_UpdatesBasedOnLastGetAt(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now()

	staleTime := now.Add(-2 * time.Minute).UTC()
	recentTime := now.Add(-30 * time.Second).UTC()

	res1 := createTestReservation(t, repo, "uuid-stale", "waiting", now.Add(-10*time.Minute), nil)
	res2 := createTestReservation(t, repo, "uuid-recent", "waiting", now.Add(-10*time.Minute), nil)
	_ = createTestReservation(t, repo, "uuid-generating", "generating", now.Add(-10*time.Minute), nil)

	if err := repo.UpdateLastGetAt(ctx, res1.UUID, staleTime); err != nil {
		t.Fatalf("Failed to update last_get_at: %v", err)
	}
	if err := repo.UpdateLastGetAt(ctx, res2.UUID, recentTime); err != nil {
		t.Fatalf("Failed to update last_get_at: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	staleDuration := 60 * time.Second
	count, err := repo.UpdateStaleWaitingToCanceled(ctx, staleDuration)
	if err != nil {
		t.Fatalf("UpdateStaleWaitingToCanceled failed: %v", err)
	}

	if count != 1 {
		t.Errorf("Expected 1 updated reservation, got %d", count)
	}

	staleRes, _ := repo.GetByUUID(ctx, "uuid-stale")
	if staleRes.Status != "canceled" {
		t.Errorf("Expected stale reservation to be canceled, got %s", staleRes.Status)
	}

	recentRes, _ := repo.GetByUUID(ctx, "uuid-recent")
	if recentRes.Status != "waiting" {
		t.Errorf("Expected recent reservation to remain waiting, got %s", recentRes.Status)
	}

	generatingRes, _ := repo.GetByUUID(ctx, "uuid-generating")
	if generatingRes.Status != "generating" {
		t.Errorf("Expected generating reservation to remain generating, got %s", generatingRes.Status)
	}
}

/*
検証項目:
- last_get_atがNULLで、created_atが指定時間より古い予約がcanceledになること
- last_get_atがNULLで、created_atが新しい予約は変更されないこと
*/
func TestUpdateStaleWaitingToCanceled_UpdatesBasedOnCreatedAt(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now()

	oldCreatedAt := now.Add(-2 * time.Minute)
	recentCreatedAt := now.Add(-30 * time.Second)

	createTestReservation(t, repo, "uuid-old-never-polled", "waiting", oldCreatedAt, nil)
	createTestReservation(t, repo, "uuid-recent-never-polled", "waiting", recentCreatedAt, nil)

	time.Sleep(100 * time.Millisecond)

	staleDuration := 60 * time.Second
	count, err := repo.UpdateStaleWaitingToCanceled(ctx, staleDuration)
	if err != nil {
		t.Fatalf("UpdateStaleWaitingToCanceled failed: %v", err)
	}

	if count != 1 {
		t.Errorf("Expected 1 updated reservation, got %d", count)
	}

	oldRes, _ := repo.GetByUUID(ctx, "uuid-old-never-polled")
	if oldRes.Status != "canceled" {
		t.Errorf("Expected old never-polled reservation to be canceled, got %s", oldRes.Status)
	}

	recentRes, _ := repo.GetByUUID(ctx, "uuid-recent-never-polled")
	if recentRes.Status != "waiting" {
		t.Errorf("Expected recent never-polled reservation to remain waiting, got %s", recentRes.Status)
	}
}
