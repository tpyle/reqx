// Package extract evaluates variable-extraction rules against a request Result,
// writing the extracted values into a context variable map.
package extract

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/tidwall/gjson"
	"github.com/tpyle/reqx/internal/request"
)

// ExtractAll evaluates all Extract rules against result, writing each
// successfully extracted value to dst. It returns a slice with one entry per
// rule: nil on success, or a non-nil error on failure. Callers can inspect the
// slice to decide whether to abort or continue processing.
func ExtractAll(extracts []request.Extract, result *request.Result, dst map[string]string) []error {
	errs := make([]error, len(extracts))
	for i, e := range extracts {
		value, err := extractOne(e, result)
		if err != nil {
			errs[i] = fmt.Errorf("extract %q: %w", e.Variable, err)
			continue
		}
		dst[e.Variable] = value
	}
	return errs
}

// extractOne evaluates a single Extract rule against result and returns the
// extracted string value.
func extractOne(e request.Extract, result *request.Result) (string, error) {
	switch e.Source {
	case "status_code":
		return strconv.Itoa(result.StatusCode), nil
	case "header":
		return extractHeader(e, result)
	case "body":
		return extractBody(e, result)
	default:
		return "", fmt.Errorf("unknown source %q (must be one of: body, header, status_code)", e.Source)
	}
}

func extractHeader(e request.Extract, result *request.Result) (string, error) {
	if e.Expression == "" {
		return "", fmt.Errorf("header extraction requires a non-empty expression (header name)")
	}
	vals, ok := result.Headers[e.Expression]
	if !ok || len(vals) == 0 {
		// Try case-insensitive lookup via canonical form.
		for k, vs := range result.Headers {
			if equalFold(k, e.Expression) && len(vs) > 0 {
				return vs[0], nil
			}
		}
		return "", fmt.Errorf("header %q not found in response", e.Expression)
	}
	return vals[0], nil
}

func extractBody(e request.Extract, result *request.Result) (string, error) {
	switch e.Type {
	case "jsonpath":
		return extractJSONPath(e.Expression, result.Body)
	case "regex":
		return extractRegex(e.Expression, result.Body)
	case "full":
		return string(result.Body), nil
	default:
		return "", fmt.Errorf("unknown extraction type %q (must be one of: jsonpath, regex, full)", e.Type)
	}
}

// extractJSONPath uses gjson to evaluate a dot-path expression against the
// response body. The leading "$." prefix is stripped if present.
func extractJSONPath(expression string, body []byte) (string, error) {
	path := stripJSONPathPrefix(expression)
	result := gjson.GetBytes(body, path)
	if !result.Exists() {
		return "", fmt.Errorf("jsonpath %q: path not found in response body", expression)
	}
	// Return the raw string for string types, otherwise the JSON representation.
	if result.Type == gjson.String {
		return result.String(), nil
	}
	return result.Raw, nil
}

// extractRegex applies a regular expression to the response body. If the
// pattern contains a capture group, the first capture group is returned;
// otherwise the full match is returned.
func extractRegex(pattern string, body []byte) (string, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return "", fmt.Errorf("compile regex %q: %w", pattern, err)
	}

	matches := re.FindSubmatch(body)
	if matches == nil {
		return "", fmt.Errorf("regex %q: no match found in response body", pattern)
	}
	if len(matches) > 1 {
		return string(matches[1]), nil
	}
	return string(matches[0]), nil
}

// stripJSONPathPrefix removes a leading "$." or "$" from a JSONPath expression
// so it is compatible with the gjson path syntax.
func stripJSONPathPrefix(expr string) string {
	if len(expr) >= 2 && expr[0] == '$' && expr[1] == '.' {
		return expr[2:]
	}
	if len(expr) >= 1 && expr[0] == '$' {
		return expr[1:]
	}
	return expr
}

// equalFold reports whether s and t are equal under Unicode case folding.
func equalFold(s, t string) bool {
	if len(s) != len(t) {
		return false
	}
	for i := range s {
		cs, ct := s[i], t[i]
		if cs == ct {
			continue
		}
		if 'A' <= cs && cs <= 'Z' {
			cs += 'a' - 'A'
		}
		if 'A' <= ct && ct <= 'Z' {
			ct += 'a' - 'A'
		}
		if cs != ct {
			return false
		}
	}
	return true
}
