package worker

import (
	"context"
	"log"
	"time"

	"github.com/ano3/omikuji2025-go/internal/database"
	"github.com/ano3/omikuji2025-go/internal/ollama"
	"github.com/ano3/omikuji2025-go/internal/processor"
)

type Worker struct {
	repo          database.Repository
	ollamaClient  ollama.Client
	templatePath  string
	pollInterval  time.Duration
	staleDuration time.Duration
}

func NewWorker(
	repo database.Repository,
	ollamaClient ollama.Client,
	templatePath string,
) *Worker {
	return &Worker{
		repo:          repo,
		ollamaClient:  ollamaClient,
		templatePath:  templatePath,
		pollInterval:  2 * time.Second,
		staleDuration: 60 * time.Second,
	}
}

func (w *Worker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	log.Println("Worker started")

	for {
		select {
		case <-ctx.Done():
			log.Println("Worker stopped")
			return
		case <-ticker.C:
			w.tick(ctx)
		}
	}
}

func (w *Worker) tick(ctx context.Context) {
	canceled, err := w.repo.UpdateStaleWaitingToCanceled(ctx, w.staleDuration)
	if err != nil {
		log.Printf("Worker: failed to cancel stale reservations: %v", err)
	} else if canceled > 0 {
		log.Printf("Worker: canceled %d stale reservations", canceled)
	}

	reservation, err := w.repo.GetOldestWaiting(ctx)
	if err != nil {
		log.Printf("Worker: failed to get oldest waiting: %v", err)
		return
	}

	if reservation == nil {
		return
	}

	started, err := w.repo.TryStartProcessing(ctx, reservation.UUID)
	if err != nil {
		log.Printf("Worker: failed to start processing for %s: %v", reservation.UUID, err)
		return
	}

	if !started {
		return
	}

	log.Printf("Worker: processing reservation %s", reservation.UUID)
	reservation.Status = "generating"

	if err := processor.ProcessReservation(
		ctx,
		w.ollamaClient,
		w.repo,
		reservation,
		w.templatePath,
		reservation.UserInput,
	); err != nil {
		log.Printf("Worker: failed to process %s: %v", reservation.UUID, err)
	} else {
		log.Printf("Worker: completed reservation %s", reservation.UUID)
	}
}
