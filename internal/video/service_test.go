package video

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestFailedRenderPreservesExistingOutputAndCleansTemporaryFile(t *testing.T) {
	falsePath, err := exec.LookPath("false")
	if err != nil {
		t.Skip("false executable is unavailable")
	}
	if _, err := FindFont(""); err != nil {
		t.Skipf("no system font: %v", err)
	}
	root := t.TempDir()
	source := filepath.Join(root, "demo.go")
	if err := os.WriteFile(source, []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	outputDir := filepath.Join(root, "OUT")
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(outputDir, "demo.mov")
	if err := os.WriteFile(output, []byte("previous-valid-output"), 0o600); err != nil {
		t.Fatal(err)
	}
	config := Defaults()
	width, height, fontSize := 160, 120, 12
	config.InputDir, config.OutputDir = root, outputDir
	config.Video.Width, config.Video.Height = &width, &height
	config.Video.FPS, config.Video.Duration = 2, 1
	config.Video.IntroDuration, config.Video.OutroDuration = .2, .2
	config.Editor.FontSize = &fontSize
	config.Audio.Enabled = false
	config.Overwrite = true
	service := NewService()
	service.Encoder.Binary = falsePath
	if _, err := service.RenderFile(context.Background(), config, source, nil); err == nil {
		t.Fatal("RenderFile() unexpectedly succeeded")
	}
	content, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "previous-valid-output" {
		t.Fatalf("existing output was modified: %q", content)
	}
	temporary, err := filepath.Glob(filepath.Join(outputDir, ".demo.*.tmp.mov"))
	if err != nil {
		t.Fatal(err)
	}
	if len(temporary) != 0 {
		t.Fatalf("temporary files remain: %v", temporary)
	}
}
