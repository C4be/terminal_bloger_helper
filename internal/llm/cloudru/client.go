package cloudru

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/C4be/terminal_bloger_helper/internal/llm"
)

const maxResponseBytes = 16 << 20

// Client implements the OpenAI-compatible Cloud.ru Foundation Models API.
type Client struct {
	baseURL    string
	model      string
	apiKey     string
	httpClient *http.Client
}

// New creates a Cloud.ru provider.
func New(httpClient *http.Client, baseURL, model, apiKey string) (*Client, error) {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	normalizedURL, err := llm.NormalizeBaseURL(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid Cloud.ru base URL: %w", err)
	}
	if strings.TrimSpace(model) == "" {
		return nil, fmt.Errorf("Cloud.ru model is empty")
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("Cloud.ru API key is empty")
	}

	return &Client{
		baseURL:    normalizedURL,
		model:      strings.TrimSpace(model),
		apiKey:     strings.TrimSpace(apiKey),
		httpClient: httpClient,
	}, nil
}

// Generate sends a non-streaming chat completion request.
func (c *Client) Generate(ctx context.Context, request llm.Request) (llm.Response, error) {
	payload := chatRequest{
		Model:               c.model,
		MaxCompletionTokens: request.MaxTokens,
		Stream:              false,
	}
	if strings.TrimSpace(request.System) != "" {
		payload.Messages = append(payload.Messages, message{Role: "system", Content: request.System})
	}
	payload.Messages = append(payload.Messages, message{Role: "user", Content: request.Prompt})
	body, err := json.Marshal(payload)
	if err != nil {
		return llm.Response{}, fmt.Errorf("encode Cloud.ru request: %w", err)
	}

	endpoint, err := url.JoinPath(c.baseURL, "chat", "completions")
	if err != nil {
		return llm.Response{}, fmt.Errorf("build Cloud.ru endpoint: %w", err)
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return llm.Response{}, fmt.Errorf("create Cloud.ru request: %w", err)
	}
	httpRequest.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Accept", "application/json")

	httpResponse, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return llm.Response{}, fmt.Errorf("send Cloud.ru request: %w", err)
	}
	defer httpResponse.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(httpResponse.Body, maxResponseBytes))
	if err != nil {
		return llm.Response{}, fmt.Errorf("read Cloud.ru response: %w", err)
	}
	if httpResponse.StatusCode < http.StatusOK || httpResponse.StatusCode >= http.StatusMultipleChoices {
		return llm.Response{}, fmt.Errorf("Cloud.ru returned %s: %s", httpResponse.Status, errorMessage(responseBody))
	}

	var payloadResponse chatResponse
	if err := json.Unmarshal(responseBody, &payloadResponse); err != nil {
		return llm.Response{}, fmt.Errorf("decode Cloud.ru response: %w", err)
	}
	if len(payloadResponse.Choices) == 0 {
		return llm.Response{}, fmt.Errorf("Cloud.ru response contains no choices")
	}
	content := strings.TrimSpace(payloadResponse.Choices[0].Message.Content)
	if content == "" {
		return llm.Response{}, fmt.Errorf("Cloud.ru returned an empty response")
	}

	return llm.Response{Content: content}, nil
}

type chatRequest struct {
	Model               string    `json:"model"`
	Messages            []message `json:"messages"`
	MaxCompletionTokens int       `json:"max_completion_tokens,omitempty"`
	Stream              bool      `json:"stream"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message message `json:"message"`
	} `json:"choices"`
}

func errorMessage(body []byte) string {
	var parsed struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &parsed) == nil && strings.TrimSpace(parsed.Error.Message) != "" {
		return parsed.Error.Message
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
