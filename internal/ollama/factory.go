package ollama

import "os"

const (
	// DefaultOllamaURL is the default URL for Ollama API
	DefaultOllamaURL = "http://localhost:11434"
)

// NewClient creates a new Ollama client based on environment variables
// If OLLAMA_MOCK is set to "true", it returns a MockClient
// Otherwise, it returns a RealClient that connects to Ollama API
func NewClient() Client {
	if os.Getenv("OLLAMA_MOCK") == "true" {
		return NewMockClient()
	}

	baseURL := os.Getenv("OLLAMA_URL")
	if baseURL == "" {
		baseURL = DefaultOllamaURL
	}

	return NewRealClient(baseURL)
}
