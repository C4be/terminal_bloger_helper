// Package deps checks and optionally installs external runtime dependencies.
package deps

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Console is the small terminal surface used by dependency checks.
type Console interface {
	Confirm(context.Context, string, bool) (bool, error)
	Info(string)
	Warn(string)
	Success(string)
}

// Tool describes one external executable used by the application.
type Tool struct {
	Name        string
	Executables []string
	Purpose     string
}

// Result is one read-only dependency check result.
type Result struct {
	Tool    Tool
	Found   bool
	Paths   []string
	Missing []string
}

// Manager performs platform-aware dependency checks and installations.
type Manager struct {
	GOOS     string
	LookPath func(string) (string, error)
	Run      func(context.Context, string, ...string) error
}

// NewManager creates a production dependency manager.
func NewManager(stdin io.Reader, stdout, stderr io.Writer) *Manager {
	return &Manager{
		GOOS:     runtime.GOOS,
		LookPath: exec.LookPath,
		Run: func(ctx context.Context, name string, args ...string) error {
			command := exec.CommandContext(ctx, name, args...)
			command.Stdin = stdin
			command.Stdout = stdout
			command.Stderr = stderr
			return command.Run()
		},
	}
}

// FFmpeg returns the tools required by video rendering.
func FFmpeg() Tool {
	return Tool{Name: "FFmpeg", Executables: []string{"ffmpeg", "ffprobe"}, Purpose: "кодирование видео и аудио"}
}

// Ollama returns the tool required by offline LLM mode.
func Ollama() Tool {
	return Tool{Name: "Ollama", Executables: []string{"ollama"}, Purpose: "локальный режим генерации"}
}

// Check reports whether all executables belonging to a tool are available.
func (m *Manager) Check(tool Tool) Result {
	result := Result{Tool: tool, Found: true}
	for _, executable := range tool.Executables {
		path, err := m.LookPath(executable)
		if err != nil {
			result.Found = false
			result.Missing = append(result.Missing, executable)
			continue
		}
		result.Paths = append(result.Paths, path)
	}
	return result
}

// Ensure checks a dependency, asks permission to install it when supported,
// and verifies the result again. No installer is ever started without consent.
func (m *Manager) Ensure(ctx context.Context, console Console, tool Tool) error {
	result := m.Check(tool)
	if result.Found {
		return nil
	}

	console.Warn(fmt.Sprintf("Не найдена утилита %s (%s): %s.", tool.Name, tool.Purpose, strings.Join(result.Missing, ", ")))
	plan, ok := m.installPlan(tool)
	if !ok {
		return fmt.Errorf("%s is not installed; %s", tool.Name, installHint(m.GOOS, tool))
	}
	confirmed, err := console.Confirm(ctx, fmt.Sprintf("Установить %s командой `%s`?", tool.Name, strings.Join(append([]string{plan.command}, plan.args...), " ")), false)
	if err != nil {
		return fmt.Errorf("confirm %s installation: %w", tool.Name, err)
	}
	if !confirmed {
		return fmt.Errorf("%s is required; installation was declined", tool.Name)
	}

	console.Info("Запускаю установку " + tool.Name + "…")
	if err := m.Run(ctx, plan.command, plan.args...); err != nil {
		return fmt.Errorf("install %s: %w", tool.Name, err)
	}
	result = m.Check(tool)
	if !result.Found {
		return fmt.Errorf("%s installer finished, but these executables are still unavailable: %s", tool.Name, strings.Join(result.Missing, ", "))
	}
	console.Success(tool.Name + " установлен и доступен.")
	return nil
}

type commandPlan struct {
	command string
	args    []string
}

func (m *Manager) installPlan(tool Tool) (commandPlan, bool) {
	switch m.GOOS {
	case "darwin":
		if _, err := m.LookPath("brew"); err != nil {
			return commandPlan{}, false
		}
		if tool.Name == "FFmpeg" {
			return commandPlan{command: "brew", args: []string{"install", "ffmpeg"}}, true
		}
		if tool.Name == "Ollama" {
			return commandPlan{command: "brew", args: []string{"install", "--cask", "ollama"}}, true
		}
	case "linux":
		if tool.Name != "FFmpeg" {
			return commandPlan{}, false
		}
		for _, candidate := range []struct {
			name string
			args []string
		}{
			{name: "apt-get", args: []string{"install", "-y", "ffmpeg"}},
			{name: "dnf", args: []string{"install", "-y", "ffmpeg"}},
			{name: "pacman", args: []string{"-S", "--needed", "ffmpeg"}},
			{name: "zypper", args: []string{"install", "-y", "ffmpeg"}},
		} {
			if _, err := m.LookPath(candidate.name); err == nil {
				if os.Geteuid() == 0 {
					return commandPlan{command: candidate.name, args: candidate.args}, true
				}
				if _, err := m.LookPath("sudo"); err == nil {
					return commandPlan{command: "sudo", args: append([]string{candidate.name}, candidate.args...)}, true
				}
			}
		}
	case "windows":
		if _, err := m.LookPath("winget"); err != nil {
			return commandPlan{}, false
		}
		if tool.Name == "FFmpeg" {
			return commandPlan{command: "winget", args: []string{"install", "--id", "Gyan.FFmpeg", "-e"}}, true
		}
		if tool.Name == "Ollama" {
			return commandPlan{command: "winget", args: []string{"install", "--id", "Ollama.Ollama", "-e"}}, true
		}
	}
	return commandPlan{}, false
}

func installHint(goos string, tool Tool) string {
	if tool.Name == "FFmpeg" {
		return "install it from https://ffmpeg.org/download.html and make ffmpeg/ffprobe available in PATH"
	}
	if tool.Name == "Ollama" {
		switch goos {
		case "darwin", "windows":
			return "download the official installer from https://ollama.com/download"
		default:
			return "follow the official installation guide at https://docs.ollama.com/linux"
		}
	}
	return "install it and make it available in PATH"
}
