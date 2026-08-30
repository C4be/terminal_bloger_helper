// Package llm defines provider-neutral contracts for language-model access.
package llm

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// Request contains the provider-neutral input for text generation.
// Provider-specific options can be introduced without coupling callers to an
// implementation.
type Request struct {
	System        string
	Prompt        string
	MaxTokens     int
	ContextTokens int
}

// Response contains a completed provider response.
type Response struct {
	Content string
}

// Provider is implemented by local and remote language-model backends.
type Provider interface {
	Generate(ctx context.Context, request Request) (Response, error)
}

// NormalizeBaseURL validates an HTTP(S) provider endpoint and removes a
// trailing slash while preserving an optional path prefix such as /v1.
func NormalizeBaseURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	parsed, err := url.Parse(value)
	if err != nil {
		return "", fmt.Errorf("parse URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("URL scheme must be http or https")
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("URL host is empty")
	}
	if parsed.User != nil {
		return "", fmt.Errorf("URL must not contain credentials")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("URL must not contain a query or fragment")
	}
	return strings.TrimRight(value, "/"), nil
}
