package cmd

import (
	"fmt"
	"os"
	"sort"

	"github.com/spf13/cobra"
	reqctx "github.com/tpyle/reqx/internal/context"
)

var contextShowCmd = &cobra.Command{
	Use:   "show <context-file>",
	Short: "Print all variables in a context file",
	Args:  cobra.ExactArgs(1),
	RunE:  showContext,
}

func showContext(cmd *cobra.Command, args []string) error {
	ctx, err := reqctx.Load(args[0])
	if err != nil {
		return fmt.Errorf("load context: %w", err)
	}

	keys := make([]string, 0, len(ctx.Vars))
	for k := range ctx.Vars {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	if ctx.Name != "" {
		fmt.Fprintf(os.Stdout, "# %s\n", ctx.Name)
	}
	for _, k := range keys {
		fmt.Fprintf(os.Stdout, "%-30s = %s\n", k, ctx.Vars[k])
	}
	return nil
}
