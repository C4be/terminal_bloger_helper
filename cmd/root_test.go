package cmd

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/C4be/terminal_bloger_helper/internal/app"
	"github.com/C4be/terminal_bloger_helper/internal/buildinfo"
)

type stubApplication struct {
	runCalled    bool
	runOptions   app.RunOptions
	videoCalled  bool
	videoOptions app.VideoOptions
}

func (a *stubApplication) Run(_ context.Context, options app.RunOptions) error {
	a.runCalled = true
	a.runOptions = options
	return nil
}

func (a *stubApplication) Video(_ context.Context, options app.VideoOptions) error {
	a.videoCalled = true
	a.videoOptions = options
	return nil
}
func (*stubApplication) Doctor(context.Context, bool) error { return nil }

func (*stubApplication) ConfigPath(context.Context) (string, error) {
	return "/tmp/terminal-bloger-helper/config.yaml", nil
}

func (*stubApplication) InitConfig(context.Context) (bool, error) {
	return true, nil
}

func (*stubApplication) ConfigSummary(context.Context) (string, error) {
	return "path: /tmp/config.yaml\n", nil
}

func (*stubApplication) SetupOnline(context.Context, string, string) error {
	return nil
}

func (*stubApplication) SetOllama(context.Context, string, int) error {
	return nil
}

func TestVersionCommand(t *testing.T) {
	t.Parallel()

	application := &stubApplication{}
	command := NewRootCommand(application, buildinfo.Info{
		Version: "1.2.3",
		Commit:  "abc123",
		Date:    "2026-08-30",
	})
	output := new(bytes.Buffer)
	command.SetOut(output)
	command.SetErr(output)
	command.SetArgs([]string{"version"})

	if err := command.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("execute version command: %v", err)
	}

	for _, expected := range []string{"terminal-bloger-helper 1.2.3", "commit: abc123", "built: 2026-08-30"} {
		if !strings.Contains(output.String(), expected) {
			t.Errorf("output %q does not contain %q", output.String(), expected)
		}
	}

	if application.runCalled {
		t.Error("version command unexpectedly started the application")
	}
}

func TestRootCommandStartsApplication(t *testing.T) {
	t.Parallel()

	application := &stubApplication{}
	command := NewRootCommand(application, buildinfo.Info{})
	output := new(bytes.Buffer)
	command.SetOut(output)
	command.SetArgs([]string{"--online", "--no-web"})

	if err := command.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("execute root command: %v", err)
	}

	if !application.runCalled {
		t.Error("root command did not start the application")
	}

	if !application.runOptions.Online || application.runOptions.Web {
		t.Errorf("run options = %+v", application.runOptions)
	}
}
