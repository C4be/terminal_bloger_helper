// Package cmd contains the command-line interface for the application.
package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/C4be/terminal_bloger_helper/internal/app"
	"github.com/C4be/terminal_bloger_helper/internal/buildinfo"
)

const binaryName = "terminal-bloger-helper"

type application interface {
	Run(context.Context, app.RunOptions) error
	Video(context.Context, app.VideoOptions) error
	Doctor(context.Context, bool) error
	ConfigPath(context.Context) (string, error)
	InitConfig(context.Context) (bool, error)
	ConfigSummary(context.Context) (string, error)
	SetupOnline(context.Context, string, string) error
	SetOllama(context.Context, string, int) error
}

// Execute constructs and runs the command tree.
func Execute(ctx context.Context, application application, info buildinfo.Info) error {
	return NewRootCommand(application, info).ExecuteContext(ctx)
}

// NewRootCommand constructs the root command. It is exported to support focused
// command tests without launching a subprocess.
func NewRootCommand(application application, info buildinfo.Info) *cobra.Command {
	var online bool
	var noWeb bool
	root := &cobra.Command{
		Use:           binaryName,
		Short:         "Generate YouTube content with local Ollama or Cloud.ru models",
		Version:       info.Version,
		SilenceErrors: true,
		SilenceUsage:  true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := application.Run(cmd.Context(), app.RunOptions{Online: online, Web: !noWeb}); err != nil {
				return fmt.Errorf("run application: %w", err)
			}
			return nil
		},
	}
	root.SetVersionTemplate(binaryName + " {{.Version}}\n")
	root.Flags().BoolVar(&online, "online", false, "use Cloud.ru instead of local Ollama")
	root.Flags().BoolVar(&noWeb, "no-web", false, "disable web research and source extraction")

	root.AddCommand(newVersionCommand(info))
	root.AddCommand(newConfigCommand(application))
	root.AddCommand(newVideoCommand(application))
	root.AddCommand(newDoctorCommand(application))

	return root
}
