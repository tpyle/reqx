// Package cmd implements the reqx command-line interface.
package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/tpyle/reqx/internal/collection"
	"github.com/tpyle/reqx/internal/request"
	reqtesting "github.com/tpyle/reqx/internal/testing"
)

const (
	outputPretty = "pretty"
	outputJSON   = "json"
	outputSilent = "silent"
)

// singleRequestOutput prints the result of a single reqx run command.
type singleRequestOutput struct {
	w      io.Writer
	format string
}

// singleRunResult is the JSON representation of a single request run.
type singleRunResult struct {
	Request    string                    `json:"request"`
	Protocol   string                    `json:"protocol"`
	StatusCode int                       `json:"status_code"`
	DurationMs int64                     `json:"duration_ms"`
	Extracts   []extractRecord           `json:"extracts,omitempty"`
	Tests      []assertionRecord         `json:"tests,omitempty"`
}

type extractRecord struct {
	Variable string `json:"variable"`
	Value    string `json:"value"`
}

type assertionRecord struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message,omitempty"`
}

// printSingleResult writes the result of a single request run to w.
func printSingleResult(w io.Writer, format, requestPath string, result *request.Result, assertions []reqtesting.AssertionResult, extracted map[string]string) {
	switch format {
	case outputJSON:
		printSingleResultJSON(w, requestPath, result, assertions, extracted)
	case outputSilent:
		// nothing
	default:
		printSingleResultPretty(w, requestPath, result, assertions, extracted)
	}
}

func printSingleResultPretty(w io.Writer, requestPath string, result *request.Result, assertions []reqtesting.AssertionResult, extracted map[string]string) {
	sep := strings.Repeat("━", 55)
	fmt.Fprintf(w, "\n%s\n", sep)
	fmt.Fprintf(w, "  reqx  %s\n", requestPath)
	fmt.Fprintf(w, "  Protocol   : %s\n", strings.ToUpper(string(result.Protocol)))
	fmt.Fprintf(w, "  Status     : %d  (%dms)\n", result.StatusCode, result.DurationMs)

	if len(extracted) > 0 {
		fmt.Fprintf(w, "\n  Extracts\n")
		for k, v := range extracted {
			preview := v
			if len(preview) > 40 {
				preview = preview[:37] + "..."
			}
			fmt.Fprintf(w, "    %-20s -> %q\n", k, preview)
		}
	}

	if len(assertions) > 0 {
		fmt.Fprintf(w, "\n  Tests\n")
		for _, a := range assertions {
			status := "[PASS]"
			if !a.Passed {
				status = "[FAIL]"
			}
			if a.Passed {
				fmt.Fprintf(w, "    %s %s\n", status, a.Name)
			} else {
				fmt.Fprintf(w, "    %s %s  -- %s\n", status, a.Name, a.Message)
			}
		}
	}
	fmt.Fprintf(w, "%s\n", sep)
}

func printSingleResultJSON(w io.Writer, requestPath string, result *request.Result, assertions []reqtesting.AssertionResult, extracted map[string]string) {
	r := singleRunResult{
		Request:    requestPath,
		Protocol:   string(result.Protocol),
		StatusCode: result.StatusCode,
		DurationMs: result.DurationMs,
	}
	for k, v := range extracted {
		r.Extracts = append(r.Extracts, extractRecord{Variable: k, Value: v})
	}
	for _, a := range assertions {
		r.Tests = append(r.Tests, assertionRecord{Name: a.Name, Passed: a.Passed, Message: a.Message})
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(r) //nolint:errcheck
}

// collectionOutputWriter implements collection.OutputWriter for the CLI.
type collectionOutputWriter struct {
	w      io.Writer
	format string
}

func newCollectionOutputWriter(w io.Writer, format string) *collectionOutputWriter {
	return &collectionOutputWriter{w: w, format: format}
}

func (o *collectionOutputWriter) WriteStepResult(idx, total int, step collection.Step, result *request.Result, assertions []reqtesting.AssertionResult) {
	if o.format == outputSilent {
		return
	}

	allPassed := true
	for _, a := range assertions {
		if !a.Passed {
			allPassed = false
			break
		}
	}

	passCount := 0
	for _, a := range assertions {
		if a.Passed {
			passCount++
		}
	}

	if o.format == outputJSON {
		return // JSON summary is written in WriteSummary
	}

	fmt.Fprintf(o.w, "\n  Step %d/%d  %s  (%s)\n", idx, total, step.DisplayName(), step.Request)
	fmt.Fprintf(o.w, "    Status : %d  (%dms)\n", result.StatusCode, result.DurationMs)
	if len(assertions) > 0 {
		fmt.Fprintf(o.w, "    Tests  : %d/%d passed\n", passCount, len(assertions))
	}
	if !allPassed {
		for _, a := range assertions {
			if !a.Passed {
				fmt.Fprintf(o.w, "    [FAIL] %s  -- %s\n", a.Name, a.Message)
			}
		}
	}
}

func (o *collectionOutputWriter) WriteStepError(idx, total int, step collection.Step, err error) {
	if o.format == outputSilent {
		return
	}
	if o.format == outputJSON {
		return
	}
	fmt.Fprintf(o.w, "\n  Step %d/%d  %s\n", idx, total, step.DisplayName())
	fmt.Fprintf(o.w, "    ERROR: %v\n", err)
}

func (o *collectionOutputWriter) WriteSummary(total, passed, failed int) {
	if o.format == outputSilent {
		return
	}
	sep := strings.Repeat("━", 55)
	switch o.format {
	case outputJSON:
		r := map[string]int{"total": total, "passed": passed, "failed": failed}
		enc := json.NewEncoder(o.w)
		enc.SetIndent("", "  ")
		enc.Encode(r) //nolint:errcheck
	default:
		fmt.Fprintf(o.w, "\n%s\n", sep)
		fmt.Fprintf(o.w, "  Summary: %d/%d steps passed\n", passed, total)
	}
}
