package collection

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tpyle/reqx/internal/request"
	reqtesting "github.com/tpyle/reqx/internal/testing"
)

// captureOutput records calls to OutputWriter methods for assertions.
type captureOutput struct {
	steps    []stepRecord
	summary  summaryRecord
}

type stepRecord struct {
	index      int
	step       Step
	result     *request.Result
	assertions []reqtesting.AssertionResult
	err        error
}

type summaryRecord struct {
	total, passed, failed int
}

func (c *captureOutput) WriteStepResult(idx, total int, step Step, result *request.Result, assertions []reqtesting.AssertionResult) {
	c.steps = append(c.steps, stepRecord{index: idx, step: step, result: result, assertions: assertions})
}

func (c *captureOutput) WriteStepError(idx, total int, step Step, err error) {
	c.steps = append(c.steps, stepRecord{index: idx, step: step, err: err})
}

func (c *captureOutput) WriteSummary(total, passed, failed int) {
	c.summary = summaryRecord{total, passed, failed}
}

// mockDispatcher returns a fixed result for any request.
type mockDispatcher struct {
	results []*request.Result
	calls   int
}

func (m *mockDispatcher) Execute(_ context.Context, req *request.RequestFile, _ map[string]string) (*request.Result, error) {
	defer func() { m.calls++ }()
	if m.calls < len(m.results) {
		return m.results[m.calls], nil
	}
	return &request.Result{StatusCode: 200, Body: []byte(`{}`), Headers: make(map[string][]string)}, nil
}

func writeRequestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))
	return path
}

func TestRunCollection_BasicSequence(t *testing.T) {
	dir := t.TempDir()

	req1 := writeRequestFile(t, dir, "req1.toml", `
name     = "Req1"
protocol = "http"
[http]
method = "GET"
url    = "https://example.com/1"
`)
	req2 := writeRequestFile(t, dir, "req2.toml", `
name     = "Req2"
protocol = "http"
[http]
method = "GET"
url    = "https://example.com/2"
`)

	col := &CollectionFile{
		Name: "Test",
		Steps: []Step{
			{Request: req1, Name: "Step 1"},
			{Request: req2, Name: "Step 2"},
		},
	}

	mock := &mockDispatcher{}
	out := &captureOutput{}
	err := RunCollection(context.Background(), col, RunOptions{
		Dispatchers: map[request.Protocol]request.Dispatcher{request.ProtocolHTTP: mock},
		Output:      out,
	})

	require.NoError(t, err)
	assert.Equal(t, 2, mock.calls)
	assert.Len(t, out.steps, 2)
	assert.Equal(t, 2, out.summary.total)
	assert.Equal(t, 2, out.summary.passed)
	assert.Equal(t, 0, out.summary.failed)
}

func TestRunCollection_ContextPropagation(t *testing.T) {
	dir := t.TempDir()

	// Step 1 sets a variable via extract; step 2 uses it in its URL.
	req1 := writeRequestFile(t, dir, "login.toml", `
name     = "Login"
protocol = "http"
[http]
method = "POST"
url    = "https://example.com/login"

[[extracts]]
variable   = "token"
source     = "body"
type       = "jsonpath"
expression = "$.token"
`)
	req2 := writeRequestFile(t, dir, "profile.toml", `
name     = "Profile"
protocol = "http"
[http]
method = "GET"
url    = "https://example.com/profile"
[http.headers]
Authorization = "Bearer {{token}}"
`)

	col := &CollectionFile{
		Name:  "Auth Flow",
		Steps: []Step{{Request: req1}, {Request: req2}},
	}

	loginResult := &request.Result{
		StatusCode: 200,
		Body:       []byte(`{"token":"abc123"}`),
		Headers:    make(map[string][]string),
	}

	var lastReq *request.RequestFile
	mock := &mockDispatcher{
		results: []*request.Result{loginResult, {StatusCode: 200, Body: []byte(`{}`), Headers: make(map[string][]string)}},
	}
	// We need to capture the second request to verify the header was set.
	type captureMock struct {
		mockDispatcher
	}

	capturedHeaders := map[string]string{}
	customMock := &struct {
		calls   int
		results []*request.Result
	}{
		results: []*request.Result{loginResult, {StatusCode: 200, Body: []byte(`{}`), Headers: make(map[string][]string)}},
	}
	_ = lastReq

	out := &captureOutput{}
	err := RunCollection(context.Background(), col, RunOptions{
		Dispatchers: map[request.Protocol]request.Dispatcher{
			request.ProtocolHTTP: &funcDispatcher{func(ctx context.Context, req *request.RequestFile, vars map[string]string) (*request.Result, error) {
				customMock.calls++
				capturedHeaders[req.HTTP.Headers["Authorization"]] = req.HTTP.URL
				r := customMock.results[customMock.calls-1]
				return r, nil
			}},
		},
		Output: out,
	})
	_ = mock

	require.NoError(t, err)
	// The second step should have received the token extracted from step 1.
	_, hasToken := capturedHeaders["Bearer abc123"]
	assert.True(t, hasToken, "expected Authorization: Bearer abc123 in second request, got headers: %v", capturedHeaders)
}

// funcDispatcher adapts a function to the Dispatcher interface.
type funcDispatcher struct {
	fn func(context.Context, *request.RequestFile, map[string]string) (*request.Result, error)
}

func (f *funcDispatcher) Execute(ctx context.Context, req *request.RequestFile, vars map[string]string) (*request.Result, error) {
	return f.fn(ctx, req, vars)
}

func TestRunCollection_StopsOnFailure(t *testing.T) {
	dir := t.TempDir()

	req1 := writeRequestFile(t, dir, "r1.toml", `
name     = "R1"
protocol = "http"
[http]
method = "GET"
url    = "https://example.com"

[[tests]]
name     = "fail"
type     = "status_code"
operator = "eq"
value    = "201"
`)
	req2 := writeRequestFile(t, dir, "r2.toml", `
name     = "R2"
protocol = "http"
[http]
method = "GET"
url    = "https://example.com"
`)

	col := &CollectionFile{
		Steps: []Step{{Request: req1}, {Request: req2}},
	}

	mock := &mockDispatcher{}
	out := &captureOutput{}
	err := RunCollection(context.Background(), col, RunOptions{
		Dispatchers: map[request.Protocol]request.Dispatcher{request.ProtocolHTTP: mock},
		Output:      out,
	})

	var sfErr *StepFailureError
	require.ErrorAs(t, err, &sfErr)
	// Only one step should have been executed (stopped after first failure).
	assert.Equal(t, 1, mock.calls)
}

func TestRunCollection_ContinueOnFailure(t *testing.T) {
	dir := t.TempDir()

	req1 := writeRequestFile(t, dir, "r1.toml", `
name     = "R1"
protocol = "http"
[http]
method = "GET"
url    = "https://example.com"

[[tests]]
name     = "fail"
type     = "status_code"
operator = "eq"
value    = "201"
`)
	req2 := writeRequestFile(t, dir, "r2.toml", `
name     = "R2"
protocol = "http"
[http]
method = "GET"
url    = "https://example.com"
`)

	col := &CollectionFile{
		Steps: []Step{{Request: req1}, {Request: req2}},
	}

	mock := &mockDispatcher{}
	out := &captureOutput{}
	err := RunCollection(context.Background(), col, RunOptions{
		Dispatchers:       map[request.Protocol]request.Dispatcher{request.ProtocolHTTP: mock},
		Output:            out,
		ContinueOnFailure: true,
	})

	var sfErr *StepFailureError
	require.ErrorAs(t, err, &sfErr)
	// Both steps should have run.
	assert.Equal(t, 2, mock.calls)
}

func TestLoadCollection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "col.toml")
	content := `
name    = "My Collection"
context = "contexts/dev.toml"

[[steps]]
request = "requests/login.toml"
name    = "Login"

[[steps]]
request = "requests/profile.toml"
[steps.vars]
user_id = "42"
`
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))

	col, err := LoadCollection(path)
	require.NoError(t, err)
	assert.Equal(t, "My Collection", col.Name)
	assert.Equal(t, "contexts/dev.toml", col.Context)
	require.Len(t, col.Steps, 2)
	assert.Equal(t, "Login", col.Steps[0].Name)
	assert.Equal(t, "42", col.Steps[1].Vars["user_id"])
}
