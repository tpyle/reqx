package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:          "reqx",
	Short:        "Reusable HTTP, gRPC, and GraphQL request runner",
	SilenceUsage: true,
	Long: `reqx lets you write and run reusable API requests stored as TOML files.

Request files can share a variable context, making it easy to chain requests
(e.g. login → fetch profile) and verify API behaviour with built-in assertions.`,
}

// Execute runs the root command. Called by main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(collectionCmd)
	rootCmd.AddCommand(contextCmd)
}
