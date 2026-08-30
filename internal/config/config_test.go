package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreRoundTripAndPermissions(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "nested", "config.yaml")
	store := NewStoreAt(path)
	cfg := Defaults()
	cfg.CloudRU.APIKey = "secret-value"
	cfg.Ollama.Model = "qwen3:8b"

	if err := store.Save(cfg); err != nil {
		t.Fatalf("save config: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat config: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("config permissions = %o, want 600", got)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if loaded.Ollama.Model != "qwen3:8b" {
		t.Errorf("ollama model = %q", loaded.Ollama.Model)
	}

	redacted, err := RedactedYAML(loaded)
	if err != nil {
		t.Fatalf("redact config: %v", err)
	}
	if strings.Contains(redacted, "secret-value") {
		t.Fatal("redacted config contains API key")
	}
}

func TestMissingConfigUsesDefaults(t *testing.T) {
	t.Parallel()

	store := NewStoreAt(filepath.Join(t.TempDir(), "missing.yaml"))
	cfg, err := store.Load()
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	if cfg.CloudRU.BaseURL != DefaultCloudBaseURL {
		t.Errorf("cloud base URL = %q", cfg.CloudRU.BaseURL)
	}
	if cfg.Ollama.BaseURL != DefaultOllamaBaseURL {
		t.Errorf("ollama base URL = %q", cfg.Ollama.BaseURL)
	}
	if cfg.Ollama.ContextLength != DefaultOllamaContext {
		t.Errorf("ollama context length = %d", cfg.Ollama.ContextLength)
	}
}
