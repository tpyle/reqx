package request

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockDispatcher records the last request it received and returns a fixed result.
type mockDispatcher struct {
	lastReq *RequestFile
	result  *Result
	err     error
}

func (m *mockDispatcher) Execute(_ context.Context, req *RequestFile, _ map[string]string) (*Result, error) {
	m.lastReq = req
	return m.result, m.err
}

func TestRunRequest_DispatchesCorrectly(t *testing.T) {
	mock := &mockDispatcher{result: &Result{StatusCode: 200, Protocol: ProtocolHTTP}}
	dispatchers := map[Protocol]Dispatcher{
		ProtocolHTTP: mock,
	}

	req := &RequestFile{
		Protocol: ProtocolHTTP,
		HTTP: &HTTPConfig{
			Method: "GET",
			URL:    "https://example.com",
		},
		Tests: []TestSpec{},
	}

	result, _, err := RunRequest(context.Background(), req, map[string]string{}, dispatchers)
	require.NoError(t, err)
	assert.Equal(t, 200, result.StatusCode)
	assert.NotNil(t, mock.lastReq)
}

func TestRunRequest_NoDispatcher(t *testing.T) {
	req := &RequestFile{Protocol: ProtocolGRPC}
	_, _, err := RunRequest(context.Background(), req, map[string]string{}, map[Protocol]Dispatcher{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no dispatcher")
}

func TestRunRequest_SubstitutesVariables(t *testing.T) {
	mock := &mockDispatcher{result: &Result{StatusCode: 200}}
	dispatchers := map[Protocol]Dispatcher{ProtocolHTTP: mock}

	req := &RequestFile{
		Protocol: ProtocolHTTP,
		HTTP: &HTTPConfig{
			Method: "GET",
			URL:    "https://{{host}}/api",
			Headers: map[string]string{
				"Authorization": "Bearer {{token}}",
			},
		},
	}

	vars := map[string]string{"host": "example.com", "token": "abc123"}
	_, _, err := RunRequest(context.Background(), req, vars, dispatchers)
	require.NoError(t, err)

	assert.Equal(t, "https://example.com/api", mock.lastReq.HTTP.URL)
	assert.Equal(t, "Bearer abc123", mock.lastReq.HTTP.Headers["Authorization"])
}

func TestRunRequest_MissingVariable(t *testing.T) {
	mock := &mockDispatcher{result: &Result{StatusCode: 200}}
	dispatchers := map[Protocol]Dispatcher{ProtocolHTTP: mock}

	req := &RequestFile{
		Protocol: ProtocolHTTP,
		HTTP: &HTTPConfig{
			Method: "GET",
			URL:    "https://{{missing_host}}/api",
		},
	}

	_, _, err := RunRequest(context.Background(), req, map[string]string{}, dispatchers)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_host")
}

func TestRunRequest_SubstitutesTestValues(t *testing.T) {
	mock := &mockDispatcher{result: &Result{StatusCode: 200}}
	dispatchers := map[Protocol]Dispatcher{ProtocolHTTP: mock}

	req := &RequestFile{
		Protocol: ProtocolHTTP,
		HTTP:     &HTTPConfig{Method: "GET", URL: "https://example.com"},
		Tests: []TestSpec{
			{Name: "ID matches", Type: "jsonpath", Operator: "eq", Expression: "$.id", Value: "{{expected_id}}"},
		},
	}

	vars := map[string]string{"expected_id": "42"}
	_, substituted, err := RunRequest(context.Background(), req, vars, dispatchers)
	require.NoError(t, err)
	assert.Equal(t, "42", substituted.Tests[0].Value)
}

func TestSubstituteAnyMap(t *testing.T) {
	m := map[string]any{
		"key":    "{{var}}",
		"number": 42,
		"nested": map[string]any{
			"inner": "{{other}}",
		},
	}
	vars := map[string]string{"var": "hello", "other": "world"}

	result, err := substituteAnyMap(m, vars)
	require.NoError(t, err)
	assert.Equal(t, "hello", result["key"])
	assert.Equal(t, 42, result["number"])
	nested := result["nested"].(map[string]any)
	assert.Equal(t, "world", nested["inner"])
}
