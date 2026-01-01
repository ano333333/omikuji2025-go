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

func main() {
	rand.Seed(time.Now().UnixNano())

	http.HandleFunc("/api/omikuji", omikujiHandler)
	http.HandleFunc("/health", healthHandler)

	port := "8080"
	log.Printf("Starting server on port %s...", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
