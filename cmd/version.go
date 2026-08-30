package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/C4be/terminal_bloger_helper/internal/buildinfo"
)

func newVersionCommand(info buildinfo.Info) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print build version information",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintf(
				cmd.OutOrStdout(),
				"%s %s\ncommit: %s\nbuilt: %s\n",
				binaryName,
				info.Version,
				info.Commit,
				info.Date,
			)
			if err != nil {
				return fmt.Errorf("write version information: %w", err)
			}

			return nil
		},
	}
}
