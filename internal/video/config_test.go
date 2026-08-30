package video

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigUsesDefaultsAndRejectsUnknownFields(t *testing.T) {
	config, err := LoadConfig("")
	if err != nil {
		t.Fatalf("LoadConfig defaults: %v", err)
	}
	if config.Video.FPS != 90 || !config.Audio.Enabled || config.InputDir != "IN" {
		t.Fatalf("unexpected defaults: %+v", config)
	}

	path := filepath.Join(t.TempDir(), "invalid.yaml")
	if err := os.WriteFile(path, []byte("video:\n  fps: 30\n  typo: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(path); err == nil || !strings.Contains(err.Error(), "field typo") {
		t.Fatalf("LoadConfig unknown field error = %v", err)
	}
}

func TestConfigValidation(t *testing.T) {
	config := Defaults()
	width := 101
	height := 100
	config.Video.Width = &width
	config.Video.Height = &height
	if err := config.Validate(); err == nil || !strings.Contains(err.Error(), "even") {
		t.Fatalf("Validate() error = %v", err)
	}

	config = Defaults()
	config.Video.Duration = 4
	config.Video.IntroDuration = 2
	config.Video.OutroDuration = 2
	if err := config.Validate(); err == nil || !strings.Contains(err.Error(), "typing duration") {
		t.Fatalf("Validate() error = %v", err)
	}
}
