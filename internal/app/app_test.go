package app

import (
	"context"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/C4be/terminal_bloger_helper/internal/config"
)

func TestOnlineProviderRequiresAPIKey(t *testing.T) {
	t.Setenv("CLOUD_API_KEY", "")

	application := &App{
		logger:     slog.Default(),
		config:     config.NewStoreAt(filepath.Join(t.TempDir(), "config.yaml")),
		httpClient: http.DefaultClient,
	}
	cfg := config.Defaults()

	_, _, _, err := application.provider(context.Background(), &cfg, true)
	if err == nil || !strings.Contains(err.Error(), "API key") {
		t.Fatalf("provider error = %v, want missing API key", err)
	}
}

func TestModelSuitabilityWarning(t *testing.T) {
	t.Parallel()

	warning := modelSuitabilityWarning("qwen2.5-coder:1.5b")
	if !strings.Contains(warning, "coder") || !strings.Contains(warning, "небольшой размер") {
		t.Errorf("warning = %q", warning)
	}
	if warning := modelSuitabilityWarning("qwen3:8b"); warning != "" {
		t.Errorf("unexpected warning for qwen3:8b: %q", warning)
	}
}
