// Package testing evaluates test assertions against a request Result,
// reporting which assertions passed and which failed.
package testing

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tpyle/reqx/internal/request"
)

// AssertionResult records the outcome of a single test assertion.
type AssertionResult struct {
	// Name is the assertion's human-readable label from the TestSpec.
	Name string
	// Passed is true when the assertion succeeded.
	Passed bool
	// Message is a human-readable failure reason; empty when Passed is true.
	Message string
}

// RunAssertions evaluates all TestSpec assertions against result and returns
// one AssertionResult per spec in the same order.
func RunAssertions(specs []request.TestSpec, result *request.Result) []AssertionResult {
	out := make([]AssertionResult, len(specs))
	for i, spec := range specs {
		out[i] = runOne(spec, result)
	}
	return out
}

func runOne(spec request.TestSpec, result *request.Result) AssertionResult {
	var actual string
	var err error

	switch spec.Type {
	case "status_code":
		actual = strconv.Itoa(result.StatusCode)
	case "jsonpath":
		actual, err = getJSONPath(spec.Expression, result.Body)
		if err != nil && spec.Operator != "not_exists" {
			return fail(spec.Name, err.Error())
		}
		if err != nil && spec.Operator == "not_exists" {
			return pass(spec.Name)
		}
	case "header":
		actual, err = getHeader(spec.Header, result.Headers)
		if err != nil && spec.Operator != "not_exists" {
			return fail(spec.Name, err.Error())
		}
		if err != nil && spec.Operator == "not_exists" {
			return pass(spec.Name)
		}
	case "body_contains":
		if strings.Contains(string(result.Body), spec.Value) {
			return pass(spec.Name)
		}
		return fail(spec.Name, fmt.Sprintf("body does not contain %q", spec.Value))
	case "body_regex":
		return assertBodyRegex(spec, result.Body)
	case "duration_ms":
		actual = strconv.FormatInt(result.DurationMs, 10)
	default:
		return fail(spec.Name, fmt.Sprintf("unknown test type %q", spec.Type))
	}

	return applyOperator(spec.Name, spec.Operator, actual, spec.Value)
}

func assertBodyRegex(spec request.TestSpec, body []byte) AssertionResult {
	re, err := regexp.Compile(spec.Value)
	if err != nil {
		return fail(spec.Name, fmt.Sprintf("invalid regex %q: %v", spec.Value, err))
	}
	if re.Match(body) {
		return pass(spec.Name)
	}
	return fail(spec.Name, fmt.Sprintf("body does not match regex %q", spec.Value))
}

func applyOperator(name, operator, actual, expected string) AssertionResult {
	switch operator {
	case "exists":
		// actual is non-empty by the time we reach here (errors handled above)
		return pass(name)
	case "not_exists":
		return fail(name, fmt.Sprintf("expected value to not exist but got %q", actual))
	case "eq":
		if actual == expected {
			return pass(name)
		}
		return fail(name, fmt.Sprintf("expected eq %q, got %q", expected, actual))
	case "ne":
		if actual != expected {
			return pass(name)
		}
		return fail(name, fmt.Sprintf("expected ne %q, but got equal value", expected))
	case "contains":
		if strings.Contains(actual, expected) {
			return pass(name)
		}
		return fail(name, fmt.Sprintf("expected %q to contain %q", actual, expected))
	case "matches":
		re, err := regexp.Compile(expected)
		if err != nil {
			return fail(name, fmt.Sprintf("invalid regex %q: %v", expected, err))
		}
		if re.MatchString(actual) {
			return pass(name)
		}
		return fail(name, fmt.Sprintf("%q does not match regex %q", actual, expected))
	case "gt", "lt", "gte", "lte":
		return numericCompare(name, operator, actual, expected)
	default:
		return fail(name, fmt.Sprintf("unknown operator %q", operator))
	}
}

func numericCompare(name, operator, actual, expected string) AssertionResult {
	a, err := strconv.ParseFloat(actual, 64)
	if err != nil {
		return fail(name, fmt.Sprintf("cannot convert actual %q to number: %v", actual, err))
	}
	e, err := strconv.ParseFloat(expected, 64)
	if err != nil {
		return fail(name, fmt.Sprintf("cannot convert expected %q to number: %v", expected, err))
	}

	var ok bool
	switch operator {
	case "gt":
		ok = a > e
	case "lt":
		ok = a < e
	case "gte":
		ok = a >= e
	case "lte":
		ok = a <= e
	}

	if ok {
		return pass(name)
	}
	return fail(name, fmt.Sprintf("expected %s %g, got %g", operator, e, a))
}

// getJSONPath evaluates a gjson-compatible path against the response body.
// The leading "$." prefix is stripped if present.
func getJSONPath(expression string, body []byte) (string, error) {
	path := stripJSONPathPrefix(expression)
	r := gjson.GetBytes(body, path)
	if !r.Exists() {
		return "", fmt.Errorf("jsonpath %q: path not found in response body", expression)
	}
	if r.Type == gjson.String {
		return r.String(), nil
	}
	return r.Raw, nil
}

func getHeader(header string, headers map[string][]string) (string, error) {
	if header == "" {
		return "", fmt.Errorf("header assertion requires a non-empty \"header\" field")
	}
	for k, vs := range headers {
		if strings.EqualFold(k, header) && len(vs) > 0 {
			return vs[0], nil
		}
	}
	return "", fmt.Errorf("header %q not found in response", header)
}

func stripJSONPathPrefix(expr string) string {
	if len(expr) >= 2 && expr[0] == '$' && expr[1] == '.' {
		return expr[2:]
	}
	if len(expr) >= 1 && expr[0] == '$' {
		return expr[1:]
	}
	return expr
}

func pass(name string) AssertionResult {
	return AssertionResult{Name: name, Passed: true}
}

func fail(name, message string) AssertionResult {
	return AssertionResult{Name: name, Passed: false, Message: message}
}
