package ollama

import (
	"context"
	"time"
)

// MockClient is a mock client that returns test responses without calling Ollama
type MockClient struct{}

// NewMockClient creates a new MockClient instance
func NewMockClient() *MockClient {
	return &MockClient{}
}

// Chat returns a mock response without calling Ollama API
func (c *MockClient) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	// Return a mock response based on the request
	return &ChatResponse{
		Model:     req.Model,
		CreatedAt: time.Now().Format(time.RFC3339),
		Message: Message{
			Role:    "assistant",
			Content: "これはモックレスポンスです。実際のOllamaとは疎通していません。",
		},
		Done: true,
	}, nil
}
