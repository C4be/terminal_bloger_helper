package cmd

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/C4be/terminal_bloger_helper/internal/app"
	"github.com/C4be/terminal_bloger_helper/internal/buildinfo"
)

func TestVideoCLIOverridesYAMLIncludingFalseBoolean(t *testing.T) {
	path := filepath.Join(t.TempDir(), "video.yaml")
	content := []byte("video:\n  fps: 30\neditor:\n  line_numbers: true\naudio:\n  enabled: false\n")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	application := &stubApplication{}
	command := NewRootCommand(application, buildinfo.Info{})
	command.SetArgs([]string{"video", "render-file", "demo.go", "--config", path, "--fps", "24", "--line-numbers=false"})
	if err := command.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("ExecuteContext() error = %v", err)
	}
	if !application.videoCalled || application.videoOptions.Action != app.VideoRenderFile {
		t.Fatalf("video options = %+v", application.videoOptions)
	}
	config := application.videoOptions.Config
	if config.Video.FPS != 24 || config.Editor.LineNumbers || config.Audio.Enabled {
		t.Fatalf("merged config = %+v", config)
	}
}

func TestVideoCompatibilityFlags(t *testing.T) {
	application := &stubApplication{}
	command := NewRootCommand(application, buildinfo.Info{})
	command.SetArgs([]string{
		"video", "render-file", "demo.go", "--mute", "--uniform-typing",
		"--no-cursor", "--no-window-frame", "--no-line-numbers",
		"--intro-duration", "1", "--outro-duration", "1", "--keyboard-volume", "0.4",
	})
	if err := command.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("ExecuteContext() error = %v", err)
	}
	config := application.videoOptions.Config
	if config.Audio.Enabled || config.Typing.NaturalTyping || config.Typing.CursorEnabled || config.Editor.WindowFrame || config.Editor.LineNumbers {
		t.Fatalf("compatibility flags were not applied: %+v", config)
	}
	if config.Video.IntroDuration != 1 || config.Video.OutroDuration != 1 || config.Audio.Volume != .4 {
		t.Fatalf("compatibility numeric flags were not applied: %+v", config)
	}
	if config.InputDir != "." {
		t.Fatalf("render-file default input dir = %q, want source parent", config.InputDir)
	}
}
