package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func newConfigCommand(application application) *cobra.Command {
	command := &cobra.Command{
		Use:   "config",
		Short: "Inspect or update provider configuration",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			summary, err := application.ConfigSummary(cmd.Context())
			if err != nil {
				return fmt.Errorf("read configuration: %w", err)
			}
			if _, err := fmt.Fprint(cmd.OutOrStdout(), summary); err != nil {
				return fmt.Errorf("write configuration: %w", err)
			}
			return nil
		},
	}

	command.AddCommand(newConfigInitCommand(application))
	command.AddCommand(newSetupOnlineCommand(application))
	command.AddCommand(newSetOllamaCommand(application))

	return command
}

func newConfigInitCommand(application application) *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create the default user configuration file",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			created, err := application.InitConfig(cmd.Context())
			if err != nil {
				return fmt.Errorf("initialize configuration: %w", err)
			}
			path, err := application.ConfigPath(cmd.Context())
			if err != nil {
				return fmt.Errorf("resolve configuration path: %w", err)
			}
			status := "Configuration already exists"
			if created {
				status = "Configuration created"
			}
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n", status, path); err != nil {
				return fmt.Errorf("write configuration status: %w", err)
			}
			return nil
		},
	}
}

func newSetupOnlineCommand(application application) *cobra.Command {
	var baseURL string
	var model string
	command := &cobra.Command{
		Use:   "setup-online",
		Short: "Securely configure Cloud.ru access",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := application.SetupOnline(cmd.Context(), baseURL, model); err != nil {
				return fmt.Errorf("configure Cloud.ru: %w", err)
			}
			return nil
		},
	}
	command.Flags().StringVar(&baseURL, "base-url", "", "Cloud.ru Foundation Models base URL (preserves current value when omitted)")
	command.Flags().StringVar(&model, "model", "", "Cloud.ru model name (preserves current value when omitted)")
	return command
}

func newSetOllamaCommand(application application) *cobra.Command {
	var baseURL string
	var contextLength int
	command := &cobra.Command{
		Use:   "set-ollama",
		Short: "Configure the local Ollama API endpoint",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(baseURL) == "" && contextLength == 0 {
				return fmt.Errorf("specify --base-url and/or --context-length")
			}
			if err := application.SetOllama(cmd.Context(), baseURL, contextLength); err != nil {
				return fmt.Errorf("configure Ollama: %w", err)
			}
			return nil
		},
	}
	command.Flags().StringVar(&baseURL, "base-url", "", "Ollama API base URL (preserves current value when omitted)")
	command.Flags().IntVar(&contextLength, "context-length", 0, "Ollama context window (for example 32768)")
	return command
}
