package deps

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeConsole struct {
	confirm bool
}

func (f *fakeConsole) Confirm(context.Context, string, bool) (bool, error) { return f.confirm, nil }
func (*fakeConsole) Info(string)                                           {}
func (*fakeConsole) Warn(string)                                           {}
func (*fakeConsole) Success(string)                                        {}

func TestEnsureInstallsFFmpegWithHomebrewAfterConfirmation(t *testing.T) {
	installed := false
	manager := &Manager{
		GOOS: "darwin",
		LookPath: func(name string) (string, error) {
			if name == "brew" || installed {
				return "/bin/" + name, nil
			}
			return "", errors.New("not found")
		},
		Run: func(_ context.Context, name string, args ...string) error {
			if name != "brew" || strings.Join(args, " ") != "install ffmpeg" {
				t.Fatalf("unexpected installer: %s %v", name, args)
			}
			installed = true
			return nil
		},
	}

	if err := manager.Ensure(context.Background(), &fakeConsole{confirm: true}, FFmpeg()); err != nil {
		t.Fatalf("Ensure() error = %v", err)
	}
}

func TestEnsureDoesNotInstallWithoutConfirmation(t *testing.T) {
	manager := &Manager{
		GOOS: "darwin",
		LookPath: func(name string) (string, error) {
			if name == "brew" {
				return "/opt/homebrew/bin/brew", nil
			}
			return "", errors.New("not found")
		},
		Run: func(context.Context, string, ...string) error {
			t.Fatal("installer must not run")
			return nil
		},
	}

	if err := manager.Ensure(context.Background(), &fakeConsole{}, FFmpeg()); err == nil || !strings.Contains(err.Error(), "declined") {
		t.Fatalf("Ensure() error = %v", err)
	}
}
