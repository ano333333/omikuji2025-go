package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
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

		// Call the handler function
		ctx := context.Background()
		req := &handlers.GetReservationRequest{UUID: uuid}
		resp, err := handlers.GetReservation(ctx, ollamaClient, repo, req, templatePath)

		// Handle errors
		if err != nil {
			if httpErr, ok := err.(*apperrors.HTTPError); ok {
				http.Error(w, httpErr.Message, httpErr.StatusCode)
				return
			}
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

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

		// Decode JSON request body
		var req handlers.PostReservationRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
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
				http.Error(w, httpErr.Message, httpErr.StatusCode)
				return
			}
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Return 201 Created with JSON response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(resp)
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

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
