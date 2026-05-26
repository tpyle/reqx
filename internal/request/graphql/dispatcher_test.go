package graphql

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tpyle/reqx/internal/request"
)

func TestDispatcher_Query(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		body, _ := io.ReadAll(r.Body)
		var payload map[string]any
		require.NoError(t, json.Unmarshal(body, &payload))

		assert.Equal(t, "{ user { id } }", payload["query"])
		vars := payload["variables"].(map[string]any)
		assert.Equal(t, "42", vars["id"])

		w.WriteHeader(200)
		w.Write([]byte(`{"data":{"user":{"id":"42"}}}`))
	}))
	defer srv.Close()

	d := NewDispatcher(nil)
	req := &request.RequestFile{
		Protocol: request.ProtocolGraphQL,
		GraphQL: &request.GraphQLConfig{
			URL:       srv.URL + "/graphql",
			Operation: "query",
			Query:     request.GraphQLQuery{Body: "{ user { id } }"},
			Variables: map[string]any{"id": "42"},
		},
	}

	result, err := d.Execute(context.Background(), req, nil)
	require.NoError(t, err)
	assert.Equal(t, 200, result.StatusCode)
	assert.Contains(t, string(result.Body), `"user"`)
}

func TestDispatcher_CustomHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer mytoken", r.Header.Get("Authorization"))
		w.WriteHeader(200)
		w.Write([]byte(`{"data":{}}`))
	}))
	defer srv.Close()

	d := NewDispatcher(nil)
	req := &request.RequestFile{
		Protocol: request.ProtocolGraphQL,
		GraphQL: &request.GraphQLConfig{
			URL:     srv.URL + "/graphql",
			Headers: map[string]string{"Authorization": "Bearer mytoken"},
			Query:   request.GraphQLQuery{Body: "{ __typename }"},
		},
	}

	result, err := d.Execute(context.Background(), req, nil)
	require.NoError(t, err)
	assert.Equal(t, 200, result.StatusCode)
}

func TestDispatcher_GraphQLErrors_StillReturnsResult(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte(`{"errors":[{"message":"not found"}]}`))
	}))
	defer srv.Close()

	d := NewDispatcher(nil)
	req := &request.RequestFile{
		Protocol: request.ProtocolGraphQL,
		GraphQL: &request.GraphQLConfig{
			URL:   srv.URL + "/graphql",
			Query: request.GraphQLQuery{Body: "{ user(id: 99) { id } }"},
		},
	}

	// GraphQL errors in the response body are NOT treated as execution errors;
	// callers should use test assertions to check for $.errors.
	result, err := d.Execute(context.Background(), req, nil)
	require.NoError(t, err)
	assert.Equal(t, 200, result.StatusCode)
	assert.Contains(t, string(result.Body), "errors")
}

func TestDispatcher_NoVariables(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var payload map[string]any
		json.Unmarshal(body, &payload)
		// variables should be omitted when nil
		_, hasVars := payload["variables"]
		assert.False(t, hasVars)
		w.WriteHeader(200)
		w.Write([]byte(`{"data":{}}`))
	}))
	defer srv.Close()

	d := NewDispatcher(nil)
	req := &request.RequestFile{
		Protocol: request.ProtocolGraphQL,
		GraphQL: &request.GraphQLConfig{
			URL:   srv.URL + "/graphql",
			Query: request.GraphQLQuery{Body: "{ __typename }"},
		},
	}

	result, err := d.Execute(context.Background(), req, nil)
	require.NoError(t, err)
	assert.Equal(t, 200, result.StatusCode)
}
