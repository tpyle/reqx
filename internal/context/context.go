// Package context manages named variable stores shared across requests
// within a run or collection. Contexts are persisted as TOML files and
// written back atomically after extract steps.
package context

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Context holds the loaded variable map and the path from which it was loaded.
type Context struct {
	Name        string            `toml:"name"`
	Description string            `toml:"description"`
	Vars        map[string]string `toml:"vars"`
	filePath    string
}

// Load reads and parses a context TOML file from the given path.
// Returns an error if the file cannot be read or parsed.
func Load(path string) (*Context, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read context file %q: %w", path, err)
	}

	var c Context
	if _, err := toml.Decode(string(data), &c); err != nil {
		return nil, fmt.Errorf("parse context file %q: %w", path, err)
	}

	if c.Vars == nil {
		c.Vars = make(map[string]string)
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve path %q: %w", path, err)
	}
	c.filePath = abs

	return &c, nil
}

// New creates an empty in-memory Context with no backing file.
// Save is a no-op on contexts created this way.
func New(name string) *Context {
	return &Context{
		Name: name,
		Vars: make(map[string]string),
	}
}

// FilePath returns the absolute path of the file this context was loaded from,
// or an empty string if it was created in-memory.
func (c *Context) FilePath() string {
	return c.filePath
}

// Get retrieves a variable value. Returns ("", false) if the variable is not set.
func (c *Context) Get(key string) (string, bool) {
	v, ok := c.Vars[key]
	return v, ok
}

// Set writes a variable into the in-memory map. Call Save to persist.
func (c *Context) Set(key, value string) {
	c.Vars[key] = value
}

// Delete removes a variable from the in-memory map. Call Save to persist.
func (c *Context) Delete(key string) {
	delete(c.Vars, key)
}

// Snapshot returns a shallow copy of the variable map suitable for per-step
// override merging.
func (c *Context) Snapshot() map[string]string {
	out := make(map[string]string, len(c.Vars))
	for k, v := range c.Vars {
		out[k] = v
	}
	return out
}

// Save atomically writes the context back to its source file.
// If the context was created in-memory (no file path), Save is a no-op.
func (c *Context) Save() error {
	if c.filePath == "" {
		return nil
	}

	dir := filepath.Dir(c.filePath)
	tmp, err := os.CreateTemp(dir, ".reqx-ctx-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file for context save: %w", err)
	}
	tmpName := tmp.Name()

	enc := toml.NewEncoder(tmp)
	if err := enc.Encode(c); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("encode context: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpName, c.filePath); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("rename temp to context file: %w", err)
	}
	return nil
}

// MergeOverrides returns a new ephemeral Context backed by a merged copy of
// base.Vars and the provided overrides. The returned context has no file path
// and Save is a no-op, so extracted values from a step using this context must
// be propagated back to the original context manually.
func MergeOverrides(base *Context, overrides map[string]string) *Context {
	merged := make(map[string]string, len(base.Vars)+len(overrides))
	for k, v := range base.Vars {
		merged[k] = v
	}
	for k, v := range overrides {
		merged[k] = v
	}
	return &Context{
		Name: base.Name,
		Vars: merged,
	}
}
