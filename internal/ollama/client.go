package ollama

import "context"

// Client is an interface for communicating with Ollama
type Client interface {
	// Chat sends a chat request to Ollama and returns the response
	Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)
}
