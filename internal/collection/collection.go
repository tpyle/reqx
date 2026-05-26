// Package collection loads and executes ordered sequences of requests,
// sharing a single variable context across all steps.
package collection

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

// CollectionFile is the top-level struct for a collection TOML file.
type CollectionFile struct {
	Name        string `toml:"name"`
	Description string `toml:"description"`
	// Context is the default context file path. Overridable with --context.
	Context string `toml:"context"`
	Steps   []Step `toml:"steps"`
}

// Step represents one entry in the collection's ordered request sequence.
type Step struct {
	// Request is the path to the request TOML file.
	Request string `toml:"request"`
	// Name is an optional human-readable label override for output.
	Name string `toml:"name"`
	// Vars holds per-step variable overrides that are merged on top of the
	// shared context for this step only and do not persist after the step.
	Vars map[string]string `toml:"vars"`
}

// DisplayName returns the step's display name: the Name field if set,
// otherwise the Request path.
func (s Step) DisplayName() string {
	if s.Name != "" {
		return s.Name
	}
	return s.Request
}

// LoadCollection reads and parses a collection TOML file from path. It returns
// an error if the file cannot be read, cannot be parsed, or contains no steps.
func LoadCollection(path string) (*CollectionFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read collection file %q: %w", path, err)
	}

	var col CollectionFile
	if _, err := toml.Decode(string(data), &col); err != nil {
		return nil, fmt.Errorf("parse collection file %q: %w", path, err)
	}

	return &col, nil
}
