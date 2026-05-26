package context

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeContextFile(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "ctx-*.toml")
	require.NoError(t, err)
	_, err = f.WriteString(content)
	require.NoError(t, err)
	require.NoError(t, f.Close())
	return f.Name()
}

func TestLoad(t *testing.T) {
	t.Run("valid file", func(t *testing.T) {
		path := writeContextFile(t, `
name        = "dev"
description = "Development"

[vars]
base_url = "http://localhost"
token    = "abc123"
`)
		ctx, err := Load(path)
		require.NoError(t, err)
		assert.Equal(t, "dev", ctx.Name)
		assert.Equal(t, "Development", ctx.Description)
		v, ok := ctx.Get("base_url")
		assert.True(t, ok)
		assert.Equal(t, "http://localhost", v)
		v, ok = ctx.Get("token")
		assert.True(t, ok)
		assert.Equal(t, "abc123", v)
	})

	t.Run("missing file returns error", func(t *testing.T) {
		_, err := Load("/nonexistent/path/ctx.toml")
		require.Error(t, err)
	})

	t.Run("invalid TOML returns error", func(t *testing.T) {
		path := writeContextFile(t, "not valid toml ]][[")
		_, err := Load(path)
		require.Error(t, err)
	})

	t.Run("empty vars section", func(t *testing.T) {
		path := writeContextFile(t, `name = "empty"`)
		ctx, err := Load(path)
		require.NoError(t, err)
		assert.NotNil(t, ctx.Vars)
		assert.Empty(t, ctx.Vars)
	})

	t.Run("file path is absolute", func(t *testing.T) {
		path := writeContextFile(t, `name = "test"`)
		ctx, err := Load(path)
		require.NoError(t, err)
		assert.True(t, filepath.IsAbs(ctx.FilePath()))
	})
}

func TestGetSet(t *testing.T) {
	ctx := New("test")

	_, ok := ctx.Get("missing")
	assert.False(t, ok)

	ctx.Set("key", "value")
	v, ok := ctx.Get("key")
	assert.True(t, ok)
	assert.Equal(t, "value", v)

	ctx.Set("key", "updated")
	v, ok = ctx.Get("key")
	assert.True(t, ok)
	assert.Equal(t, "updated", v)
}

func TestDelete(t *testing.T) {
	ctx := New("test")
	ctx.Set("key", "value")
	ctx.Delete("key")
	_, ok := ctx.Get("key")
	assert.False(t, ok)

	ctx.Delete("nonexistent") // should not panic
}

func TestSnapshot(t *testing.T) {
	ctx := New("test")
	ctx.Set("a", "1")
	ctx.Set("b", "2")

	snap := ctx.Snapshot()
	assert.Equal(t, map[string]string{"a": "1", "b": "2"}, snap)

	// Mutating snapshot should not affect original
	snap["c"] = "3"
	_, ok := ctx.Get("c")
	assert.False(t, ok)
}

func TestSave(t *testing.T) {
	t.Run("round-trip load save load", func(t *testing.T) {
		path := writeContextFile(t, `
name = "save-test"
[vars]
existing = "value"
`)
		ctx, err := Load(path)
		require.NoError(t, err)

		ctx.Set("new_key", "new_value")
		require.NoError(t, ctx.Save())

		ctx2, err := Load(path)
		require.NoError(t, err)
		v, ok := ctx2.Get("new_key")
		assert.True(t, ok)
		assert.Equal(t, "new_value", v)
		v, ok = ctx2.Get("existing")
		assert.True(t, ok)
		assert.Equal(t, "value", v)
	})

	t.Run("save on in-memory context is no-op", func(t *testing.T) {
		ctx := New("mem")
		require.NoError(t, ctx.Save()) // must not error
	})
}

func TestMergeOverrides(t *testing.T) {
	base := New("base")
	base.Set("a", "1")
	base.Set("b", "2")

	merged := MergeOverrides(base, map[string]string{"b": "overridden", "c": "3"})

	v, _ := merged.Get("a")
	assert.Equal(t, "1", v)
	v, _ = merged.Get("b")
	assert.Equal(t, "overridden", v)
	v, _ = merged.Get("c")
	assert.Equal(t, "3", v)

	// Base should be unmodified
	v, _ = base.Get("b")
	assert.Equal(t, "2", v)
	_, ok := base.Get("c")
	assert.False(t, ok)

	// Merged context has no file path; Save is a no-op
	assert.Empty(t, merged.FilePath())
	require.NoError(t, merged.Save())
}
