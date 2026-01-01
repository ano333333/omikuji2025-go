package ollama

import (
	"context"
	"time"
)

// TestClient is a configurable mock client for testing
// This client allows you to set custom responses or error behavior
type TestClient struct {
	// Response is the ChatResponse to return
	Response *ChatResponse
	// Err is the error to return
	Err error
	// CallCount tracks how many times Chat was called
	CallCount int
	// LastRequest stores the last ChatRequest received
	LastRequest *ChatRequest
}

// NewTestClient creates a new TestClient with a default test response
func NewTestClient() *TestClient {
	return &TestClient{
		Response: &ChatResponse{
			Model:     "test-model",
			CreatedAt: time.Now().Format(time.RFC3339),
			Message: Message{
				Role:    "assistant",
				Content: "これはテスト用のレスポンスです。",
			},
			Done: true,
		},
		Err: nil,
	}
}

// NewTestClientWithResponse creates a new TestClient with a custom response
func NewTestClientWithResponse(response *ChatResponse) *TestClient {
	return &TestClient{
		Response: response,
		Err:      nil,
	}
}

// NewTestClientWithError creates a new TestClient that returns an error
func NewTestClientWithError(err error) *TestClient {
	return &TestClient{
		Response: nil,
		Err:      err,
	}
}

// Chat returns the configured response or error
func (c *TestClient) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	c.CallCount++
	c.LastRequest = &req

	if c.Err != nil {
		return nil, c.Err
	}

	return c.Response, nil
}

// Reset resets the call count and last request
func (c *TestClient) Reset() {
	c.CallCount = 0
	c.LastRequest = nil
}
