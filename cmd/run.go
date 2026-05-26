package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	reqctx "github.com/tpyle/reqx/internal/context"
	"github.com/tpyle/reqx/internal/extract"
	"github.com/tpyle/reqx/internal/request"
	reqgraphql "github.com/tpyle/reqx/internal/request/graphql"
	reqgrpc "github.com/tpyle/reqx/internal/request/grpc"
	reqhttp "github.com/tpyle/reqx/internal/request/http"
	reqtesting "github.com/tpyle/reqx/internal/testing"
)

var runCmd = &cobra.Command{
	Use:   "run <request-file>",
	Short: "Execute a single request file",
	Args:  cobra.ExactArgs(1),
	RunE:  runRequest,
}

var (
	runContextPath  string
	runVarOverrides []string
	runOutput       string
)

func init() {
	runCmd.Flags().StringVar(&runContextPath, "context", "", "Path to a context TOML file providing variables")
	runCmd.Flags().StringArrayVar(&runVarOverrides, "var", nil, "Override a variable: key=value (repeatable)")
	runCmd.Flags().StringVar(&runOutput, "output", outputPretty, "Output format: pretty, json, or silent")
}

func runRequest(cmd *cobra.Command, args []string) error {
	requestPath := args[0]

	req, err := request.LoadRequest(requestPath)
	if err != nil {
		return fmt.Errorf("load request: %w", err)
	}

	vars, ctx, err := buildVars(runContextPath, runVarOverrides)
	if err != nil {
		return err
	}

	dispatchers := defaultDispatchers()
	result, substituted, err := request.RunRequest(context.Background(), req, vars, dispatchers)
	if err != nil {
		return fmt.Errorf("run request: %w", err)
	}

	// Use the substituted request's Extracts and Tests so that {{variable}}
	// references in expression values are already resolved.
	extracted := map[string]string{}
	extractErrs := extract.ExtractAll(substituted.Extracts, result, extracted)
	for _, e := range extractErrs {
		if e != nil {
			fmt.Fprintf(os.Stderr, "warning: extract failed: %v\n", e)
		}
	}
	for k, v := range extracted {
		ctx.Set(k, v)
	}
	if len(extracted) > 0 {
		if err := ctx.Save(); err != nil {
			fmt.Fprintf(os.Stderr, "warning: save context: %v\n", err)
		}
	}

	assertions := reqtesting.RunAssertions(substituted.Tests, result)

	printSingleResult(os.Stdout, runOutput, requestPath, result, assertions, extracted)

	for _, a := range assertions {
		if !a.Passed {
			return fmt.Errorf("one or more assertions failed")
		}
	}
	return nil
}

// buildVars loads the context file (if any), applies CLI overrides, and returns
// the merged variable map alongside the mutable context for saving extracts.
func buildVars(contextPath string, varFlags []string) (map[string]string, *reqctx.Context, error) {
	var ctx *reqctx.Context
	if contextPath != "" {
		c, err := reqctx.Load(contextPath)
		if err != nil {
			return nil, nil, fmt.Errorf("load context: %w", err)
		}
		ctx = c
	} else {
		ctx = reqctx.New("")
	}

	vars := ctx.Snapshot()
	for _, kv := range varFlags {
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) != 2 {
			return nil, nil, fmt.Errorf("invalid --var flag %q: expected key=value", kv)
		}
		vars[parts[0]] = parts[1]
		ctx.Set(parts[0], parts[1])
	}
	return vars, ctx, nil
}

// defaultDispatchers returns the standard set of protocol dispatchers.
func defaultDispatchers() map[request.Protocol]request.Dispatcher {
	return map[request.Protocol]request.Dispatcher{
		request.ProtocolHTTP:    reqhttp.NewDispatcher(nil),
		request.ProtocolHTTPS:   reqhttp.NewDispatcher(nil),
		request.ProtocolGraphQL: reqgraphql.NewDispatcher(nil),
		request.ProtocolGRPC:    reqgrpc.NewDispatcher(nil),
	}
}
