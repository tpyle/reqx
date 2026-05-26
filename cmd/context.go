package cmd

import (
	"github.com/spf13/cobra"
)

// contextCmd is the parent command for context subcommands.
var contextCmd = &cobra.Command{
	Use:   "context",
	Short: "Inspect and modify context variable files",
}

func init() {
	contextCmd.AddCommand(contextShowCmd)
	contextCmd.AddCommand(contextSetCmd)
}
