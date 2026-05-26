package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tpyle/reqx/internal/collection"
)

var collectionRunCmd = &cobra.Command{
	Use:   "run <collection-file>",
	Short: "Execute all requests in a collection",
	Args:  cobra.ExactArgs(1),
	RunE:  runCollection,
}

var (
	colContextPath      string
	colVarOverrides     []string
	colOutput           string
	colContinueOnFail   bool
)

func init() {
	collectionRunCmd.Flags().StringVar(&colContextPath, "context", "", "Path to a context TOML file (overrides collection default)")
	collectionRunCmd.Flags().StringArrayVar(&colVarOverrides, "var", nil, "Override a variable: key=value (repeatable)")
	collectionRunCmd.Flags().StringVar(&colOutput, "output", outputPretty, "Output format: pretty, json, or silent")
	collectionRunCmd.Flags().BoolVar(&colContinueOnFail, "continue-on-failure", false, "Continue running steps after a failure")
}

func runCollection(cmd *cobra.Command, args []string) error {
	collectionPath := args[0]

	col, err := collection.LoadCollection(collectionPath)
	if err != nil {
		return fmt.Errorf("load collection: %w", err)
	}

	varOverrides, err := parseVarFlags(colVarOverrides)
	if err != nil {
		return err
	}

	out := newCollectionOutputWriter(os.Stdout, colOutput)

	if colOutput == outputPretty {
		fmt.Fprintf(os.Stdout, "\nreqx collection  %s\n", collectionPath)
	}

	opts := collection.RunOptions{
		ContextPath:       colContextPath,
		VarOverrides:      varOverrides,
		Dispatchers:       defaultDispatchers(),
		Output:            out,
		ContinueOnFailure: colContinueOnFail,
	}

	if err := collection.RunCollection(context.Background(), col, opts); err != nil {
		var sfErr *collection.StepFailureError
		if errors.As(err, &sfErr) {
			return fmt.Errorf("collection failed: %d step(s) did not pass", len(sfErr.FailedSteps))
		}
		return err
	}
	return nil
}

// parseVarFlags converts a slice of "key=value" strings to a map.
func parseVarFlags(flags []string) (map[string]string, error) {
	out := make(map[string]string, len(flags))
	for _, kv := range flags {
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid --var flag %q: expected key=value", kv)
		}
		out[parts[0]] = parts[1]
	}
	return out, nil
}
