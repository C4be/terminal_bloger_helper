package cloudru

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/C4be/terminal_bloger_helper/internal/llm"
)

func TestGenerate(t *testing.T) {
	t.Parallel()

	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Path != "/v1/chat/completions" {
			t.Errorf("path = %q", request.URL.Path)
		}
		if got := request.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("authorization = %q", got)
		}
		var payload chatRequest
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if payload.Model != "test-model" || payload.MaxCompletionTokens != 321 {
			t.Errorf("unexpected payload: %+v", payload)
		}
		if len(payload.Messages) != 2 || payload.Messages[0].Role != "system" || payload.Messages[0].Content != "execute" || payload.Messages[1].Content != "hello" {
			t.Errorf("unexpected messages: %+v", payload.Messages)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"choices":[{"message":{"role":"assistant","content":"answer"}}]}`)),
		}, nil
	})}

	client, err := New(httpClient, "https://example.test/v1", "test-model", "test-key")
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	result, err := client.Generate(context.Background(), llm.Request{System: "execute", Prompt: "hello", MaxTokens: 321})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if result.Content != "answer" {
		t.Errorf("content = %q", result.Content)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}
