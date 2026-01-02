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
	"strings"
	"time"

	"github.com/ano3/omikuji2025-go/internal/database"
	apperrors "github.com/ano3/omikuji2025-go/internal/errors"
	"github.com/ano3/omikuji2025-go/internal/handlers"
	"github.com/ano3/omikuji2025-go/internal/ollama"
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

func makeReservationHandler(ollamaClient ollama.Client, repo database.Repository, templatePath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Extract UUID from path /api/reservation/:uuid
		uuid := strings.TrimPrefix(r.URL.Path, "/api/reservation/")
		if uuid == "" {
			http.Error(w, "UUID is required", http.StatusBadRequest)
			return
		}

		log.Printf("GET /api/reservation/%s", uuid)

		// Call the handler function
		ctx := context.Background()
		req := &handlers.GetReservationRequest{UUID: uuid}
		resp, err := handlers.GetReservation(ctx, ollamaClient, repo, req, templatePath)

		// Handle errors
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

		// Return JSON response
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

		// Call business logic
		ctx := context.Background()
		resp, err := handlers.PostReservation(ctx, repo, &req)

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

	// Initialize database repository
	repo, err := database.NewSQLiteRepository("omikuji.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer repo.Close()

	// Initialize Ollama client
	ollamaClient := ollama.NewClient()

	// Template path for Ollama prompts
	templatePath := "templates/omikuji_prompt.json"

	http.HandleFunc("/api/omikuji", omikujiHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api/reservation", makeCreateReservationHandler(repo))
	http.HandleFunc("/api/reservation/", makeReservationHandler(ollamaClient, repo, templatePath))

	port := "8080"
	log.Printf("Starting server on port %s...", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
