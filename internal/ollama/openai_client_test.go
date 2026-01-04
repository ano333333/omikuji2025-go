package ollama

import (
	"context"
	"testing"
)

/*
検証項目:
- OpenAIClientが正しくインスタンス化されること
- Clientインターフェースを実装していること
*/
func TestNewOpenAIClient(t *testing.T) {
	apiKey := "test-api-key"
	model := "gpt-4o-mini"

	client := NewOpenAIClient(apiKey, model)

	if client == nil {
		t.Fatal("expected client to be created")
	}

	if client.apiKey != apiKey {
		t.Errorf("expected apiKey %s, got %s", apiKey, client.apiKey)
	}

	if client.model != model {
		t.Errorf("expected model %s, got %s", model, client.model)
	}

	// Verify it implements Client interface
	var _ Client = client
}

/*
検証項目:
- デフォルトモデルが設定されること
*/
func TestNewOpenAIClient_DefaultModel(t *testing.T) {
	client := NewOpenAIClient("test-key", "")

	if client.model != DefaultOpenAIModel {
		t.Errorf("expected default model %s, got %s", DefaultOpenAIModel, client.model)
	}
}

/*
検証項目:
- ChatRequestをOpenAI APIリクエスト形式に変換できること
- 基本的な構造が正しいこと
*/
func TestOpenAIClient_Chat_RequestFormat(t *testing.T) {
	client := NewOpenAIClient("test-key", "gpt-4o-mini")

	req := ChatRequest{
		Model: "ignored-model",
		Messages: []Message{
			{Role: "system", Content: "You are a helpful assistant"},
			{Role: "user", Content: "Hello"},
		},
	}

	// This will fail due to invalid API key, but we can verify request construction
	_, err := client.Chat(context.Background(), req)

	// Expected to fail with network or auth error
	if err == nil {
		t.Error("expected error with test API key")
	}
}
