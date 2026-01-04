package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/ano3/omikuji2025-go/internal/database"
	apperrors "github.com/ano3/omikuji2025-go/internal/errors"
	"github.com/ano3/omikuji2025-go/internal/handlers"
	"github.com/ano3/omikuji2025-go/internal/ollama"
	"github.com/ano3/omikuji2025-go/internal/worker"
)

type OmikujiResponse struct {
	Fortune string `json:"fortune"`
	Message string `json:"message"`
}

var fortunes = []struct {
	fortune string
	message string
}{
	{"大吉", "素晴らしい一年になるでしょう！"},
	{"吉", "良いことがありそうです。"},
	{"中吉", "まずまずの運勢です。"},
	{"小吉", "小さな幸せが訪れます。"},
	{"末吉", "後半に運気が上がります。"},
	{"凶", "気をつけて過ごしましょう。"},
}

func omikujiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	fortune := fortunes[rand.Intn(len(fortunes))]
	response := OmikujiResponse{
		Fortune: fortune.fortune,
		Message: fortune.message,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "OK")
}

func makeReservationHandler(repo database.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		uuid := strings.TrimPrefix(r.URL.Path, "/api/reservation/")
		if uuid == "" {
			http.Error(w, "UUID is required", http.StatusBadRequest)
			return
		}

		log.Printf("GET /api/reservation/%s", uuid)

		ctx := context.Background()
		req := &handlers.GetReservationRequest{UUID: uuid}
		resp, err := handlers.GetReservation(ctx, repo, req)

		if err != nil {
			if httpErr, ok := err.(*apperrors.HTTPError); ok {
				log.Printf("Error for UUID %s: %s (status %d)", uuid, httpErr.Message, httpErr.StatusCode)
				http.Error(w, httpErr.Message, httpErr.StatusCode)
				return
			}
			log.Printf("Internal error for UUID %s: %v", uuid, err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		log.Printf("Response for UUID %s: status=%s", uuid, resp.Status)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}

func makeCreateReservationHandler(repo database.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Validate HTTP method
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		log.Printf("POST /api/reservation")

		// Decode JSON request body
		var req handlers.PostReservationRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Printf("Failed to decode request body: %v", err)
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		// Extract client IP
		clientIP := handlers.ExtractClientIP(r)
		log.Printf("Client IP: %s", clientIP)

		// Call business logic
		ctx := context.Background()
		resp, err := handlers.PostReservation(ctx, repo, &req, clientIP)

		// Handle errors
		if err != nil {
			if httpErr, ok := err.(*apperrors.HTTPError); ok {
				log.Printf("Error creating reservation: %s (status %d)", httpErr.Message, httpErr.StatusCode)
				http.Error(w, httpErr.Message, httpErr.StatusCode)
				return
			}
			log.Printf("Internal error creating reservation: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		log.Printf("Created reservation: UUID=%s", resp.UUID)

		// Return 201 Created with JSON response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(resp)
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	// Setup logging to both file and stdout
	logFile, err := os.OpenFile("server.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer logFile.Close()
	multiWriter := io.MultiWriter(os.Stdout, logFile)
	log.SetOutput(multiWriter)
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Determine database path based on environment
	env := os.Getenv("ENVIRONMENT")
	var dbPath string
	switch env {
	case "development":
		dbPath = "db/dev/omikuji.db"
	case "test":
		dbPath = "db/test/omikuji.db"
	case "staging":
		dbPath = "db/stg/omikuji.db"
	case "production":
		dbPath = "omikuji.db"
	default:
		// Default to development environment
		dbPath = "db/dev/omikuji.db"
	}
	log.Printf("Using database: %s (ENVIRONMENT=%s)", dbPath, env)

	// Determine server port based on environment
	portEnv := os.Getenv("PORT")
	var port string
	if portEnv != "" {
		port = portEnv
	} else {
		switch env {
		case "development":
			port = "8000"
		case "test":
			port = "8001"
		case "staging":
			port = "8080"
		case "production":
			port = "8080"
		default:
			port = "8000"
		}
	}
	log.Printf("Server port: %s (PORT=%s, ENVIRONMENT=%s)", port, portEnv, env)

	// Initialize database repository
	repo, err := database.NewSQLiteRepository(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer repo.Close()

	// Initialize Ollama client
	ollamaClient := ollama.NewClient()

	// Template path for Ollama prompts
	templatePath := "templates/omikuji_prompt.json"

	// Initialize worker
	w := worker.NewWorker(repo, ollamaClient, templatePath)

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start worker in goroutine
	go w.Start(ctx)

	// Setup signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// HTTP handlers
	http.HandleFunc("/api/omikuji", omikujiHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api/reservation", makeCreateReservationHandler(repo))
	http.HandleFunc("/api/reservation/", makeReservationHandler(repo))

	// Start HTTP server in goroutine
	server := &http.Server{Addr: ":" + port}

	go func() {
		log.Printf("Starting server on port %s...", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	// Wait for shutdown signal
	<-sigChan
	log.Println("Shutdown signal received")

	// Cancel worker context
	cancel()

	// Shutdown HTTP server gracefully
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	log.Println("Server stopped")
}
