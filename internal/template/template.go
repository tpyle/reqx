// Package template provides {{variable}} substitution for string values.
// Variables are referenced using double-curly-brace syntax: {{name}}.
package template

import (
	"fmt"
	"regexp"
	"strings"
)

var varPattern = regexp.MustCompile(`\{\{([^}]+)\}\}`)

// Substitute replaces all occurrences of {{key}} in input with the
// corresponding value from vars. Returns an error listing every variable
// that was referenced but not found in vars.
func Substitute(input string, vars map[string]string) (string, error) {
	var missing []string
	result := varPattern.ReplaceAllStringFunc(input, func(match string) string {
		key := strings.TrimSpace(match[2 : len(match)-2])
		if v, ok := vars[key]; ok {
			return v
		}
		missing = append(missing, key)
		return match
	})
	if len(missing) > 0 {
		return result, fmt.Errorf("undefined variables: %s", strings.Join(missing, ", "))
	}
	return result, nil
}

// SubstitutePermissive replaces known variables and leaves unknown ones
// untouched. Useful when a template will be resolved in multiple passes or
// when missing variables should not be treated as errors.
func SubstitutePermissive(input string, vars map[string]string) string {
	return varPattern.ReplaceAllStringFunc(input, func(match string) string {
		key := strings.TrimSpace(match[2 : len(match)-2])
		if v, ok := vars[key]; ok {
			return v
		}
		return match
	})
}

// SubstituteMap applies Substitute to every value in m, returning a new map
// with all variables resolved. Returns the first error encountered.
func SubstituteMap(m map[string]string, vars map[string]string) (map[string]string, error) {
	out := make(map[string]string, len(m))
	for k, v := range m {
		resolved, err := Substitute(v, vars)
		if err != nil {
			return nil, fmt.Errorf("key %q: %w", k, err)
		}
		out[k] = resolved
	}
	return out, nil
}
