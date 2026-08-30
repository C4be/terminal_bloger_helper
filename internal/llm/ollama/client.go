package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/C4be/terminal_bloger_helper/internal/llm"
)

const maxResponseBytes = 16 << 20

// Client implements Ollama's local HTTP API.
type Client struct {
	baseURL    string
	model      string
	httpClient *http.Client
}

// New creates an Ollama provider. model may be empty when the client is used
// only to discover installed models.
func New(httpClient *http.Client, baseURL, model string) (*Client, error) {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	normalizedURL, err := llm.NormalizeBaseURL(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid Ollama base URL: %w", err)
	}

	return &Client{
		baseURL:    normalizedURL,
		model:      strings.TrimSpace(model),
		httpClient: httpClient,
	}, nil
}

// Models returns the names of locally available Ollama models.
func (c *Client) Models(ctx context.Context) ([]string, error) {
	endpoint, err := url.JoinPath(c.baseURL, "api", "tags")
	if err != nil {
		return nil, fmt.Errorf("build Ollama models endpoint: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create Ollama models request: %w", err)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("connect to Ollama at %s: %w (is `ollama serve` running?)", c.baseURL, err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("read Ollama models response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("Ollama returned %s: %s", response.Status, compactError(body))
	}

	var payload struct {
		Models []struct {
			Name  string `json:"name"`
			Model string `json:"model"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode Ollama models response: %w", err)
	}

	models := make([]string, 0, len(payload.Models))
	seen := make(map[string]struct{}, len(payload.Models))
	for _, item := range payload.Models {
		name := strings.TrimSpace(item.Model)
		if name == "" {
			name = strings.TrimSpace(item.Name)
		}
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		models = append(models, name)
	}
	sort.Strings(models)

	return models, nil
}

// Generate sends a non-streaming generation request to Ollama.
func (c *Client) Generate(ctx context.Context, request llm.Request) (llm.Response, error) {
	if c.model == "" {
		return llm.Response{}, fmt.Errorf("Ollama model is empty")
	}

	type options struct {
		NumPredict int `json:"num_predict,omitempty"`
		NumContext int `json:"num_ctx,omitempty"`
	}
	body, err := json.Marshal(struct {
		Model   string  `json:"model"`
		System  string  `json:"system,omitempty"`
		Prompt  string  `json:"prompt"`
		Stream  bool    `json:"stream"`
		Options options `json:"options,omitempty"`
	}{
		Model:   c.model,
		System:  request.System,
		Prompt:  request.Prompt,
		Stream:  false,
		Options: options{NumPredict: request.MaxTokens, NumContext: request.ContextTokens},
	})
	if err != nil {
		return llm.Response{}, fmt.Errorf("encode Ollama request: %w", err)
	}

	endpoint, err := url.JoinPath(c.baseURL, "api", "generate")
	if err != nil {
		return llm.Response{}, fmt.Errorf("build Ollama generate endpoint: %w", err)
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return llm.Response{}, fmt.Errorf("create Ollama request: %w", err)
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Accept", "application/json")

	httpResponse, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return llm.Response{}, fmt.Errorf("send request to Ollama: %w", err)
	}
	defer httpResponse.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(httpResponse.Body, maxResponseBytes))
	if err != nil {
		return llm.Response{}, fmt.Errorf("read Ollama response: %w", err)
	}
	if httpResponse.StatusCode < http.StatusOK || httpResponse.StatusCode >= http.StatusMultipleChoices {
		return llm.Response{}, fmt.Errorf("Ollama returned %s: %s", httpResponse.Status, compactError(responseBody))
	}

	var payload struct {
		Response string `json:"response"`
		Error    string `json:"error"`
	}
	if err := json.Unmarshal(responseBody, &payload); err != nil {
		return llm.Response{}, fmt.Errorf("decode Ollama response: %w", err)
	}
	if payload.Error != "" {
		return llm.Response{}, fmt.Errorf("Ollama generation failed: %s", payload.Error)
	}
	content := strings.TrimSpace(payload.Response)
	if content == "" {
		return llm.Response{}, fmt.Errorf("Ollama returned an empty response")
	}

	return llm.Response{Content: content}, nil
}

func compactError(body []byte) string {
	var parsed struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &parsed) == nil && strings.TrimSpace(parsed.Error) != "" {
		return parsed.Error
	}

	message := strings.TrimSpace(string(body))
	if len(message) > 1_000 {
		message = message[:1_000] + "…"
	}
	if message == "" {
		message = "empty error response"
	}
	return message
}

// GenerationModels removes models that are clearly intended only for
// embeddings and cannot satisfy text-generation requests.
func GenerationModels(models []string) []string {
	result := make([]string, 0, len(models))
	for _, model := range models {
		lower := strings.ToLower(model)
		if strings.Contains(lower, "embed") || strings.Contains(lower, "embedding") {
			continue
		}
		result = append(result, model)
	}
	return result
}
