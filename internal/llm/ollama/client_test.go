package ollama

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/C4be/terminal_bloger_helper/internal/llm"
)

func TestModelsAndGenerate(t *testing.T) {
	t.Parallel()

	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		var body string
		switch request.URL.Path {
		case "/api/tags":
			body = `{"models":[{"name":"zeta:latest"},{"model":"alpha:8b"}]}`
		case "/api/generate":
			var payload struct {
				System  string `json:"system"`
				Prompt  string `json:"prompt"`
				Options struct {
					NumPredict int `json:"num_predict"`
					NumContext int `json:"num_ctx"`
				} `json:"options"`
			}
			if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
				t.Errorf("decode generate request: %v", err)
			}
			if payload.System != "execute" || payload.Prompt != "hello" || payload.Options.NumPredict != 654 || payload.Options.NumContext != 32_768 {
				t.Errorf("unexpected generate payload: %+v", payload)
			}
			body = `{"response":"local answer","done":true}`
		default:
			return &http.Response{StatusCode: http.StatusNotFound, Status: "404 Not Found", Header: make(http.Header), Body: io.NopCloser(strings.NewReader("not found"))}, nil
		}
		return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})}

	client, err := New(httpClient, "http://ollama.test", "alpha:8b")
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	models, err := client.Models(context.Background())
	if err != nil {
		t.Fatalf("list models: %v", err)
	}
	if want := []string{"alpha:8b", "zeta:latest"}; !reflect.DeepEqual(models, want) {
		t.Errorf("models = %v, want %v", models, want)
	}

	result, err := client.Generate(context.Background(), llm.Request{System: "execute", Prompt: "hello", MaxTokens: 654, ContextTokens: 32_768})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if result.Content != "local answer" {
		t.Errorf("content = %q", result.Content)
	}
}

func TestGenerationModelsFiltersEmbeddingModels(t *testing.T) {
	t.Parallel()

	models := GenerationModels([]string{"qwen3:8b", "nomic-embed-text:latest", "mxbai-embed-large"})
	if want := []string{"qwen3:8b"}; !reflect.DeepEqual(models, want) {
		t.Errorf("models = %v, want %v", models, want)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}
