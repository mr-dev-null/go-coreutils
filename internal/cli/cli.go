package cli

import (
	"os"

	"github.com/spf13/cobra"
)

// Execute runs cmd and exits with status 1 if it fails. Cobra prints the error
// to stderr before Execute returns, so the only work left is the exit status.
func Execute(cmd *cobra.Command) {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
