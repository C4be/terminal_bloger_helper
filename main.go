package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/C4be/terminal_bloger_helper/cmd"
	"github.com/C4be/terminal_bloger_helper/internal/app"
	"github.com/C4be/terminal_bloger_helper/internal/buildinfo"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	application, err := app.New(logger)
	if err != nil {
		logger.Error("initialize application", "error", err)
		os.Exit(1)
	}

	if err := cmd.Execute(ctx, application, buildinfo.Current()); err != nil {
		logger.Error("command failed", "error", err)
		os.Exit(1)
	}
}
