package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	reqctx "github.com/tpyle/reqx/internal/context"
)

var contextSetCmd = &cobra.Command{
	Use:   "set <context-file> <key> <value>",
	Short: "Write a variable to a context file",
	Args:  cobra.ExactArgs(3),
	RunE:  setContextVar,
}

func setContextVar(cmd *cobra.Command, args []string) error {
	contextPath, key, value := args[0], args[1], args[2]

	ctx, err := reqctx.Load(contextPath)
	if err != nil {
		return fmt.Errorf("load context: %w", err)
	}

	ctx.Set(key, value)

	if err := ctx.Save(); err != nil {
		return fmt.Errorf("save context: %w", err)
	}

	fmt.Printf("Set %s in %s\n", key, contextPath)
	return nil
}
