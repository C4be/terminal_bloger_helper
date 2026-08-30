package output

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSaveCreatesResponseInRequestedDirectory(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	now := time.Date(2026, time.August, 30, 12, 0, 0, 0, time.UTC)
	path, err := Save(directory, now, Metadata{Template: "video-angles", Mode: "offline", Model: "qwen3"}, "# Answer")
	if err != nil {
		t.Fatalf("save response: %v", err)
	}
	if filepath.Dir(path) != directory {
		t.Errorf("saved in %q, want %q", filepath.Dir(path), directory)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if !strings.Contains(string(content), "# Answer") || !strings.Contains(string(content), "model: qwen3") {
		t.Errorf("unexpected content: %s", content)
	}
}
