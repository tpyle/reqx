package cmd

import (
	"github.com/spf13/cobra"
)

// collectionCmd is the parent command for collection subcommands.
var collectionCmd = &cobra.Command{
	Use:   "collection",
	Short: "Manage and run collections of requests",
}

func init() {
	collectionCmd.AddCommand(collectionRunCmd)
}
