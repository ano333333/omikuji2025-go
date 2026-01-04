package ollama

import (
	"os"
	"strings"
)

const (
	// DefaultOllamaURL is the default URL for Ollama API
	DefaultOllamaURL = "http://localhost:11434"
)

// NewClient creates a new LLM client based on environment variables
// Priority:
// 1. If OLLAMA_MOCK is set to "true", returns MockClient
// 2. If LLM_SERVER is set to "openai", returns OpenAIClient
// 3. Otherwise, returns RealClient (Ollama)
func NewClient() Client {
	// Priority 1: Mock client
	if os.Getenv("OLLAMA_MOCK") == "true" {
		return NewMockClient()
	}

	// Priority 2: OpenAI client
	llmServer := strings.ToLower(os.Getenv("LLM_SERVER"))
	if llmServer == "openai" {
		apiKey, err := loadOpenAIKey()
		if err != nil {
			panic("LLM_SERVER=openai but failed to load API key: " + err.Error())
		}
		return NewOpenAIClient(apiKey, "gpt-5-mini-2025-08-07")
	}

	// Default: Ollama client
	baseURL := os.Getenv("OLLAMA_URL")
	if baseURL == "" {
		baseURL = DefaultOllamaURL
	}

	return NewRealClient(baseURL)
}

// loadOpenAIKey reads the OpenAI API key from .openai-api-key file
func loadOpenAIKey() (string, error) {
	data, err := os.ReadFile(".openai-api-key")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}
