package cmd

import "github.com/spf13/cobra"

func newDoctorCommand(application application) *cobra.Command {
	var install bool
	command := &cobra.Command{
		Use:   "doctor",
		Short: "Check Ollama, FFmpeg and a video font",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			return application.Doctor(command.Context(), install)
		},
	}
	command.Flags().BoolVar(&install, "install", false, "offer installation for missing supported utilities")
	return command
}
