// Package config owns configuration defaults, loading, and persistence.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	appDirectory          = "terminal-bloger-helper"
	fileName              = "config.yaml"
	DefaultCloudBaseURL   = "https://foundation-models.api.cloud.ru/v1"
	DefaultCloudModel     = "openai/gpt-oss-120b"
	DefaultOllamaBaseURL  = "http://localhost:11434"
	DefaultOllamaContext  = 32_768
	cloudAPIKeyEnvVarName = "CLOUD_API_KEY"
)

// Config contains user-selectable provider settings.
type Config struct {
	CloudRU CloudRUConfig `yaml:"cloudru"`
	Ollama  OllamaConfig  `yaml:"ollama"`
}

// CloudRUConfig configures the online Foundation Models provider.
type CloudRUConfig struct {
	BaseURL string `yaml:"base_url"`
	Model   string `yaml:"model"`
	APIKey  string `yaml:"api_key"`
}

// OllamaConfig configures the local Ollama provider.
type OllamaConfig struct {
	BaseURL       string `yaml:"base_url"`
	Model         string `yaml:"model,omitempty"`
	ContextLength int    `yaml:"context_length"`
}

// Store loads and atomically persists configuration at a specific path.
type Store struct {
	path string
}

// Path returns the platform-appropriate path for the user config file.
func Path() (string, error) {
	directory, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config directory: %w", err)
	}

	return filepath.Join(directory, appDirectory, fileName), nil
}

// NewStore creates a store in the standard per-user config directory.
func NewStore() (*Store, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}

	return NewStoreAt(path), nil
}

// NewStoreAt creates a store at path. It is primarily useful for tests.
func NewStoreAt(path string) *Store {
	return &Store{path: path}
}

// Path returns this store's config file path.
func (s *Store) Path() string {
	return s.path
}

// Defaults returns a valid initial configuration.
func Defaults() Config {
	return Config{
		CloudRU: CloudRUConfig{
			BaseURL: DefaultCloudBaseURL,
			Model:   DefaultCloudModel,
		},
		Ollama: OllamaConfig{
			BaseURL:       DefaultOllamaBaseURL,
			ContextLength: DefaultOllamaContext,
		},
	}
}

// Load reads configuration. A missing file is treated as default settings.
func (s *Store) Load() (Config, error) {
	content, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return Defaults(), nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", s.path, err)
	}

	cfg := Defaults()
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %q: %w", s.path, err)
	}
	applyDefaults(&cfg)

	return cfg, nil
}

// Ensure creates the default config if it is missing and preserves an
// existing file unchanged.
func (s *Store) Ensure() (bool, error) {
	if _, err := os.Stat(s.path); err == nil {
		return false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, fmt.Errorf("inspect config %q: %w", s.path, err)
	}

	return true, s.Save(Defaults())
}

// Save atomically writes config with owner-only permissions.
func (s *Store) Save(cfg Config) error {
	applyDefaults(&cfg)

	content, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}

	directory := filepath.Dir(s.path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return fmt.Errorf("create config directory %q: %w", directory, err)
	}

	temporary, err := os.CreateTemp(directory, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary config: %w", err)
	}
	temporaryPath := temporary.Name()
	defer func() { _ = os.Remove(temporaryPath) }()

	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("set temporary config permissions: %w", err)
	}
	if _, err := temporary.Write(content); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write temporary config: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("sync temporary config: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary config: %w", err)
	}
	if err := os.Rename(temporaryPath, s.path); err != nil {
		return fmt.Errorf("replace config %q: %w", s.path, err)
	}

	return nil
}

// RedactedYAML returns config suitable for terminal output.
func RedactedYAML(cfg Config) (string, error) {
	if strings.TrimSpace(cfg.CloudRU.APIKey) != "" {
		cfg.CloudRU.APIKey = "***configured***"
	}

	content, err := yaml.Marshal(cfg)
	if err != nil {
		return "", fmt.Errorf("encode redacted config: %w", err)
	}

	return string(content), nil
}

func applyDefaults(cfg *Config) {
	if strings.TrimSpace(cfg.CloudRU.BaseURL) == "" {
		cfg.CloudRU.BaseURL = DefaultCloudBaseURL
	}
	if strings.TrimSpace(cfg.CloudRU.Model) == "" {
		cfg.CloudRU.Model = DefaultCloudModel
	}
	if strings.TrimSpace(cfg.Ollama.BaseURL) == "" {
		cfg.Ollama.BaseURL = DefaultOllamaBaseURL
	}
	if cfg.Ollama.ContextLength <= 0 {
		cfg.Ollama.ContextLength = DefaultOllamaContext
	}
}

// CloudAPIKey resolves the API key without copying an environment secret into
// persisted configuration. The environment variable takes precedence.
func CloudAPIKey(cfg Config) string {
	if key := strings.TrimSpace(os.Getenv(cloudAPIKeyEnvVarName)); key != "" {
		return key
	}
	return strings.TrimSpace(cfg.CloudRU.APIKey)
}
