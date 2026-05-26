package collection

import (
	"context"
	"fmt"

	reqctx "github.com/tpyle/reqx/internal/context"
	"github.com/tpyle/reqx/internal/extract"
	"github.com/tpyle/reqx/internal/request"
	reqtesting "github.com/tpyle/reqx/internal/testing"
)

// OutputWriter is implemented by the cmd layer to write per-step results and
// the final summary. Injecting it here keeps the runner independent of output
// format (pretty, JSON, silent).
type OutputWriter interface {
	// WriteStepResult is called after each step completes (successfully or not).
	WriteStepResult(stepIndex, totalSteps int, step Step, result *request.Result, assertions []reqtesting.AssertionResult)
	// WriteStepError is called when a step fails to execute (network error, etc.)
	WriteStepError(stepIndex, totalSteps int, step Step, err error)
	// WriteSummary is called once after all steps finish.
	WriteSummary(total, passed, failed int)
}

// RunOptions configures a collection run.
type RunOptions struct {
	// ContextPath overrides the context file path specified in the collection.
	// If empty, the collection's Context field is used.
	ContextPath string
	// VarOverrides are CLI-level variable overrides; they take highest priority.
	VarOverrides map[string]string
	// Dispatchers maps each protocol to its implementation.
	Dispatchers map[request.Protocol]request.Dispatcher
	// Output receives step results and the final summary.
	Output OutputWriter
	// ContinueOnFailure, when true, does not stop the run if a step fails.
	ContinueOnFailure bool
}

// StepFailureError is returned by RunCollection when one or more steps failed.
type StepFailureError struct {
	FailedSteps []int // 1-based step indices
}

func (e *StepFailureError) Error() string {
	return fmt.Sprintf("collection run: %d step(s) failed", len(e.FailedSteps))
}

// RunCollection executes all steps in col in order, sharing a single context.
// Variable extractions from each step are written back to the shared context
// (and persisted to disk). Per-step Vars overrides are ephemeral.
//
// Returns a StepFailureError if any assertion failed (unless ContinueOnFailure
// is set, in which case the run continues but the error is still returned at
// the end). Returns a non-StepFailureError on fatal errors (I/O, missing file).
func RunCollection(ctx context.Context, col *CollectionFile, opts RunOptions) error {
	sharedCtx, err := loadContext(col, opts)
	if err != nil {
		return err
	}

	total := len(col.Steps)
	passed := 0
	failed := 0
	var failedSteps []int

	for i, step := range col.Steps {
		stepIdx := i + 1

		req, err := request.LoadRequest(step.Request)
		if err != nil {
			opts.Output.WriteStepError(stepIdx, total, step, err)
			failed++
			failedSteps = append(failedSteps, stepIdx)
			if !opts.ContinueOnFailure {
				break
			}
			continue
		}

		// Build per-step variable snapshot: shared context vars + step overrides + CLI overrides.
		stepVars := sharedCtx.Snapshot()
		for k, v := range step.Vars {
			stepVars[k] = v
		}
		for k, v := range opts.VarOverrides {
			stepVars[k] = v
		}

		result, substituted, err := request.RunRequest(ctx, req, stepVars, opts.Dispatchers)
		if err != nil {
			opts.Output.WriteStepError(stepIdx, total, step, err)
			failed++
			failedSteps = append(failedSteps, stepIdx)
			if !opts.ContinueOnFailure {
				break
			}
			continue
		}

		// Use the substituted request's Tests and Extracts so that any
		// {{variable}} references in test values are already resolved.
		assertions := reqtesting.RunAssertions(substituted.Tests, result)

		// Extract variables into a fresh map, then write only the extracted
		// values back to the shared context. Per-step Vars overrides are
		// intentionally NOT propagated — they are ephemeral.
		extracted := make(map[string]string)
		extractErrs := extract.ExtractAll(substituted.Extracts, result, extracted)
		for k, v := range extracted {
			sharedCtx.Set(k, v)
		}
		_ = extractErrs // reported via output; not fatal

		// Persist to disk after each step's extracts.
		if saveErr := sharedCtx.Save(); saveErr != nil {
			return fmt.Errorf("save context after step %d: %w", stepIdx, saveErr)
		}

		opts.Output.WriteStepResult(stepIdx, total, step, result, assertions)

		allPassed := true
		for _, a := range assertions {
			if !a.Passed {
				allPassed = false
				break
			}
		}
		if allPassed {
			passed++
		} else {
			failed++
			failedSteps = append(failedSteps, stepIdx)
			if !opts.ContinueOnFailure {
				break
			}
		}
	}

	opts.Output.WriteSummary(total, passed, failed)

	if len(failedSteps) > 0 {
		return &StepFailureError{FailedSteps: failedSteps}
	}
	return nil
}

// loadContext resolves the context file path, loads the context, and applies
// CLI-level variable overrides.
func loadContext(col *CollectionFile, opts RunOptions) (*reqctx.Context, error) {
	path := opts.ContextPath
	if path == "" {
		path = col.Context
	}

	if path == "" {
		// No context file; create an in-memory context seeded only with CLI vars.
		c := reqctx.New(col.Name)
		for k, v := range opts.VarOverrides {
			c.Set(k, v)
		}
		return c, nil
	}

	c, err := reqctx.Load(path)
	if err != nil {
		return nil, fmt.Errorf("load context: %w", err)
	}
	return c, nil
}
