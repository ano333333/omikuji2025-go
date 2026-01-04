package ollama

import (
	"os"
	"testing"
)

/*
検証項目:
- OLLAMA_MOCK=true の場合、MockClientが返されること
- LLM_SERVER の値に関わらず、OLLAMA_MOCK が優先されること
*/
func TestNewClient_OllamaMockPriority(t *testing.T) {
	os.Setenv("OLLAMA_MOCK", "true")
	os.Setenv("LLM_SERVER", "openai")
	defer func() {
		os.Unsetenv("OLLAMA_MOCK")
		os.Unsetenv("LLM_SERVER")
	}()

	client := NewClient()

	if _, ok := client.(*MockClient); !ok {
		t.Errorf("expected MockClient when OLLAMA_MOCK=true, got %T", client)
	}
}

/*
検証項目:
- LLM_SERVER=openai の場合、OpenAIClientが返されること（APIキーファイルが存在する場合）
*/
func TestNewClient_OpenAI(t *testing.T) {
	// Create temporary API key file
	if err := os.WriteFile(".openai-api-key", []byte("test-api-key\n"), 0600); err != nil {
		t.Fatalf("failed to create test API key file: %v", err)
	}
	defer os.Remove(".openai-api-key")

	os.Setenv("LLM_SERVER", "openai")
	defer os.Unsetenv("LLM_SERVER")

	client := NewClient()

	if _, ok := client.(*OpenAIClient); !ok {
		t.Errorf("expected OpenAIClient when LLM_SERVER=openai, got %T", client)
	}
}

/*
検証項目:
- 環境変数が設定されていない場合、RealClient（Ollama）が返されること
*/
func TestNewClient_DefaultOllama(t *testing.T) {
	os.Unsetenv("OLLAMA_MOCK")
	os.Unsetenv("LLM_SERVER")

	client := NewClient()

	if _, ok := client.(*RealClient); !ok {
		t.Errorf("expected RealClient by default, got %T", client)
	}
}

/*
検証項目:
- LLM_SERVER の値が大文字小文字を区別しないこと
*/
func TestNewClient_CaseInsensitive(t *testing.T) {
	// Create API key file once
	if err := os.WriteFile(".openai-api-key", []byte("test-key"), 0600); err != nil {
		t.Fatalf("failed to create test API key file: %v", err)
	}
	defer os.Remove(".openai-api-key")

	testCases := []string{"OpenAI", "OPENAI", "openai", "OpEnAi"}

	for _, tc := range testCases {
		t.Run(tc, func(t *testing.T) {
			os.Setenv("LLM_SERVER", tc)
			defer os.Unsetenv("LLM_SERVER")

			client := NewClient()

			if _, ok := client.(*OpenAIClient); !ok {
				t.Errorf("expected OpenAIClient for LLM_SERVER=%s, got %T", tc, client)
			}
		})
	}
}
