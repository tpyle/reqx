package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSubstitute(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		vars    map[string]string
		want    string
		wantErr bool
	}{
		{
			name:  "no variables",
			input: "hello world",
			vars:  map[string]string{},
			want:  "hello world",
		},
		{
			name:  "single variable",
			input: "hello {{name}}",
			vars:  map[string]string{"name": "world"},
			want:  "hello world",
		},
		{
			name:  "multiple variables",
			input: "{{greeting}} {{name}}!",
			vars:  map[string]string{"greeting": "Hello", "name": "Alice"},
			want:  "Hello Alice!",
		},
		{
			name:  "variable used twice",
			input: "{{x}} and {{x}}",
			vars:  map[string]string{"x": "foo"},
			want:  "foo and foo",
		},
		{
			name:  "variable with spaces in braces",
			input: "{{ name }}",
			vars:  map[string]string{"name": "trimmed"},
			want:  "trimmed",
		},
		{
			name:  "variable in URL",
			input: "https://{{host}}/api/{{version}}/users",
			vars:  map[string]string{"host": "example.com", "version": "v1"},
			want:  "https://example.com/api/v1/users",
		},
		{
			name:    "missing variable",
			input:   "{{missing}}",
			vars:    map[string]string{},
			wantErr: true,
		},
		{
			name:    "some missing variables",
			input:   "{{a}} and {{b}}",
			vars:    map[string]string{"a": "present"},
			wantErr: true,
		},
		{
			name:  "empty string",
			input: "",
			vars:  map[string]string{"x": "y"},
			want:  "",
		},
		{
			name:  "value with special characters",
			input: "{{token}}",
			vars:  map[string]string{"token": "Bearer eyJ0eXAiOiJKV1Q"},
			want:  "Bearer eyJ0eXAiOiJKV1Q",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Substitute(tt.input, tt.vars)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSubstitutePermissive(t *testing.T) {
	tests := []struct {
		name  string
		input string
		vars  map[string]string
		want  string
	}{
		{
			name:  "known variable replaced",
			input: "{{known}} and {{unknown}}",
			vars:  map[string]string{"known": "yes"},
			want:  "yes and {{unknown}}",
		},
		{
			name:  "no variables",
			input: "plain text",
			vars:  map[string]string{},
			want:  "plain text",
		},
		{
			name:  "all unknown",
			input: "{{a}} {{b}}",
			vars:  map[string]string{},
			want:  "{{a}} {{b}}",
		},
		{
			name:  "all known",
			input: "{{a}} {{b}}",
			vars:  map[string]string{"a": "1", "b": "2"},
			want:  "1 2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SubstitutePermissive(tt.input, tt.vars)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSubstituteMap(t *testing.T) {
	t.Run("all keys resolved", func(t *testing.T) {
		m := map[string]string{
			"url":   "https://{{host}}/api",
			"token": "Bearer {{secret}}",
		}
		vars := map[string]string{"host": "example.com", "secret": "abc123"}
		got, err := SubstituteMap(m, vars)
		require.NoError(t, err)
		assert.Equal(t, "https://example.com/api", got["url"])
		assert.Equal(t, "Bearer abc123", got["token"])
	})

	t.Run("missing variable returns error", func(t *testing.T) {
		m := map[string]string{"key": "{{missing}}"}
		_, err := SubstituteMap(m, map[string]string{})
		require.Error(t, err)
	})

	t.Run("empty map", func(t *testing.T) {
		got, err := SubstituteMap(map[string]string{}, map[string]string{})
		require.NoError(t, err)
		assert.Empty(t, got)
	})
}
