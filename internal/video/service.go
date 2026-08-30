package video

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/C4be/terminal_bloger_helper/assets"
)

// Progress describes an observable render step.
type Progress struct {
	Source    string
	Frame     int
	Total     int
	FileIndex int
	FileTotal int
	Stage     string
}

// Result describes one source render or skip.
type Result struct {
	Source  string
	Output  string
	Skipped bool
	Elapsed time.Duration
}

// Service coordinates scanning, rendering, audio and atomic output handling.
type Service struct {
	Encoder FFmpeg
	Now     func() time.Time
}

// NewService returns the production video service.
func NewService() *Service {
	return &Service{Encoder: FFmpeg{Binary: "ffmpeg"}, Now: time.Now}
}

// Validate checks configuration, input, output, font and audio without rendering.
func (s *Service) Validate(config Config, sourcePath string) error {
	if err := config.Validate(); err != nil {
		return err
	}
	if _, err := FindFont(config.Editor.FontPath); err != nil {
		return err
	}
	if strings.TrimSpace(sourcePath) != "" {
		info, err := os.Stat(sourcePath)
		if err != nil {
			return fmt.Errorf("inspect source: %w", err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("source is not a regular file: %s", sourcePath)
		}
		if _, err := ReadText(sourcePath); err != nil {
			return err
		}
	} else {
		files, err := Scan(config)
		if err != nil {
			return err
		}
		if len(files) == 0 {
			return fmt.Errorf("no supported source files found in %s", config.InputDir)
		}
	}
	if err := ensureWritableDirectory(config.OutputDir); err != nil {
		return err
	}
	path, cleanup, err := resolveAudio(config)
	if cleanup != nil {
		cleanup()
	}
	if err != nil {
		return err
	}
	if config.Audio.Enabled && path == "" {
		return fmt.Errorf("audio is enabled but unavailable")
	}
	return nil
}

// RenderFile renders one source, including unknown extensions as plain text.
func (s *Service) RenderFile(ctx context.Context, config Config, sourcePath string, report func(Progress)) (Result, error) {
	started := s.Now()
	if err := config.Validate(); err != nil {
		return Result{}, err
	}
	source, err := filepath.Abs(sourcePath)
	if err != nil {
		return Result{}, fmt.Errorf("resolve source: %w", err)
	}
	info, err := os.Stat(source)
	if err != nil {
		return Result{}, fmt.Errorf("inspect source: %w", err)
	}
	if !info.Mode().IsRegular() {
		return Result{}, fmt.Errorf("source is not a regular file: %s", source)
	}
	output, err := OutputPath(config, source)
	if err != nil {
		return Result{}, fmt.Errorf("resolve output: %w", err)
	}
	if outputInfo, statErr := os.Stat(output); statErr == nil && outputInfo.Mode().IsRegular() && !config.Overwrite {
		if config.SkipExisting {
			return Result{Source: source, Output: output, Skipped: true, Elapsed: s.Now().Sub(started)}, nil
		}
		return Result{}, fmt.Errorf("output already exists: %s", output)
	}
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return Result{}, fmt.Errorf("create output directory: %w", err)
	}
	content, err := ReadText(source)
	if err != nil {
		return Result{}, err
	}
	language := strings.TrimSpace(config.Language)
	if language == "" {
		language, _ = LanguageForPath(source)
	}
	if language == "" {
		language = "plaintext"
	}
	if report != nil {
		report(Progress{Source: source, Stage: "Подготавливаю шрифт, layout и подсветку синтаксиса"})
	}
	renderer, err := NewRenderer(source, content, language, config)
	if err != nil {
		return Result{}, err
	}
	defer renderer.Close()
	audioPath, audioCleanup, err := resolveAudio(config)
	if err != nil {
		return Result{}, err
	}
	if audioCleanup != nil {
		defer audioCleanup()
	}
	temporary, err := os.CreateTemp(filepath.Dir(output), "."+strings.TrimSuffix(filepath.Base(output), ".mov")+".*.tmp.mov")
	if err != nil {
		return Result{}, fmt.Errorf("create temporary output: %w", err)
	}
	temporaryPath := temporary.Name()
	if err := temporary.Close(); err != nil {
		_ = os.Remove(temporaryPath)
		return Result{}, fmt.Errorf("close temporary output: %w", err)
	}
	defer os.Remove(temporaryPath)
	if report != nil {
		report(Progress{Source: source, Stage: "FFmpeg запущен; передаю RGB-кадры потоком"})
	}
	err = s.Encoder.Encode(ctx, config, audioPath, temporaryPath, renderer.FrameRGB, func(frame, total int) {
		if report != nil {
			report(Progress{Source: source, Frame: frame, Total: total, Stage: "Рендер кадров"})
		}
	})
	if err != nil {
		return Result{}, err
	}
	if err := replaceOutput(temporaryPath, output, config.Overwrite); err != nil {
		return Result{}, err
	}
	return Result{Source: source, Output: output, Elapsed: s.Now().Sub(started)}, nil
}

// RenderAll scans the configured tree and renders in sorted order.
func (s *Service) RenderAll(ctx context.Context, config Config, report func(Progress)) ([]Result, error) {
	files, err := Scan(config)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no supported source files found in %s", config.InputDir)
	}
	results := make([]Result, 0, len(files))
	var failures []string
	for index, file := range files {
		wrappedReport := report
		if report != nil {
			report(Progress{Source: file.Path, FileIndex: index + 1, FileTotal: len(files), Stage: fmt.Sprintf("Файл %d/%d", index+1, len(files))})
			wrappedReport = func(progress Progress) {
				progress.FileIndex = index + 1
				progress.FileTotal = len(files)
				report(progress)
			}
		}
		result, renderErr := s.RenderFile(ctx, config, file.Path, wrappedReport)
		if renderErr != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", file.RelativePath, renderErr))
			if config.FailFast {
				return results, fmt.Errorf("render %s: %w", file.RelativePath, renderErr)
			}
			continue
		}
		results = append(results, result)
	}
	if len(failures) > 0 {
		return results, fmt.Errorf("%d file(s) failed:\n%s", len(failures), strings.Join(failures, "\n"))
	}
	return results, nil
}

func resolveAudio(config Config) (string, func(), error) {
	if !config.Audio.Enabled {
		return "", nil, nil
	}
	path := strings.TrimSpace(config.Audio.Path)
	if path != "" {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path, nil, nil
		}
		if path != "keyboard.mp3" {
			return "", nil, fmt.Errorf("audio file does not exist: %s", path)
		}
	}
	embedded, cleanup, err := assets.MaterializeKeyboardSound()
	if err != nil {
		return "", nil, err
	}
	return embedded, cleanup, nil
}

func ensureWritableDirectory(path string) error {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	probe, err := os.CreateTemp(path, ".write-test-*")
	if err != nil {
		return fmt.Errorf("output directory is not writable: %w", err)
	}
	name := probe.Name()
	_ = probe.Close()
	_ = os.Remove(name)
	return nil
}

func replaceOutput(temporary, output string, overwrite bool) error {
	if !overwrite {
		if _, err := os.Stat(output); err == nil {
			return fmt.Errorf("output appeared during rendering and overwrite is disabled: %s", output)
		}
	}
	if runtime.GOOS != "windows" || !overwrite {
		if err := os.Rename(temporary, output); err != nil {
			return fmt.Errorf("publish output: %w", err)
		}
		return nil
	}
	backup := output + fmt.Sprintf(".backup-%d", os.Getpid())
	hadOutput := false
	if _, err := os.Stat(output); err == nil {
		if err := os.Rename(output, backup); err != nil {
			return fmt.Errorf("backup previous output: %w", err)
		}
		hadOutput = true
	}
	if err := os.Rename(temporary, output); err != nil {
		if hadOutput {
			_ = os.Rename(backup, output)
		}
		return fmt.Errorf("publish output: %w", err)
	}
	if hadOutput {
		_ = os.Remove(backup)
	}
	return nil
}
