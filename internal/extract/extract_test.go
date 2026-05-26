package extract

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tpyle/reqx/internal/request"
)

func makeResult(statusCode int, body []byte, headers map[string][]string) *request.Result {
	if headers == nil {
		headers = make(map[string][]string)
	}
	return &request.Result{
		StatusCode: statusCode,
		Body:       body,
		Headers:    headers,
	}
}

func TestExtractAll_JSONPath(t *testing.T) {
	result := makeResult(200, []byte(`{"token":"abc123","user":{"id":42}}`), nil)
	dst := map[string]string{}

	extracts := []request.Extract{
		{Variable: "token", Source: "body", Type: "jsonpath", Expression: "$.token"},
		{Variable: "user_id", Source: "body", Type: "jsonpath", Expression: "$.user.id"},
	}

	errs := ExtractAll(extracts, result, dst)
	require.Len(t, errs, 2)
	assert.Nil(t, errs[0])
	assert.Nil(t, errs[1])
	assert.Equal(t, "abc123", dst["token"])
	assert.Equal(t, "42", dst["user_id"])
}

func TestExtractAll_StatusCode(t *testing.T) {
	result := makeResult(201, nil, nil)
	dst := map[string]string{}

	extracts := []request.Extract{
		{Variable: "status", Source: "status_code", Type: "full"},
	}

	errs := ExtractAll(extracts, result, dst)
	assert.Nil(t, errs[0])
	assert.Equal(t, "201", dst["status"])
}

func TestExtractAll_Header(t *testing.T) {
	result := makeResult(200, nil, map[string][]string{
		"X-Auth-Token": {"mytoken"},
		"Content-Type": {"application/json"},
	})
	dst := map[string]string{}

	extracts := []request.Extract{
		{Variable: "auth_token", Source: "header", Type: "full", Expression: "X-Auth-Token"},
	}

	errs := ExtractAll(extracts, result, dst)
	assert.Nil(t, errs[0])
	assert.Equal(t, "mytoken", dst["auth_token"])
}

func TestExtractAll_Regex(t *testing.T) {
	result := makeResult(200, []byte(`{"access_token":"Bearer eyJhbG","refresh":"r-token"}`), nil)
	dst := map[string]string{}

	extracts := []request.Extract{
		{Variable: "jwt", Source: "body", Type: "regex", Expression: `"access_token":"([^"]+)"`},
	}

	errs := ExtractAll(extracts, result, dst)
	assert.Nil(t, errs[0])
	assert.Equal(t, "Bearer eyJhbG", dst["jwt"])
}

func TestExtractAll_FullBody(t *testing.T) {
	body := []byte(`plain text response`)
	result := makeResult(200, body, nil)
	dst := map[string]string{}

	extracts := []request.Extract{
		{Variable: "raw", Source: "body", Type: "full"},
	}

	errs := ExtractAll(extracts, result, dst)
	assert.Nil(t, errs[0])
	assert.Equal(t, "plain text response", dst["raw"])
}

func TestExtractAll_MissingJSONPath(t *testing.T) {
	result := makeResult(200, []byte(`{"exists":"yes"}`), nil)
	dst := map[string]string{}

	extracts := []request.Extract{
		{Variable: "x", Source: "body", Type: "jsonpath", Expression: "$.missing"},
	}

	errs := ExtractAll(extracts, result, dst)
	require.NotNil(t, errs[0])
	assert.Contains(t, errs[0].Error(), "path not found")
	assert.Empty(t, dst)
}

func TestExtractAll_MissingHeader(t *testing.T) {
	result := makeResult(200, nil, map[string][]string{})
	dst := map[string]string{}

	extracts := []request.Extract{
		{Variable: "tok", Source: "header", Type: "full", Expression: "X-Missing"},
	}

	errs := ExtractAll(extracts, result, dst)
	require.NotNil(t, errs[0])
	assert.Contains(t, errs[0].Error(), "not found")
}

func TestExtractAll_RegexNoMatch(t *testing.T) {
	result := makeResult(200, []byte(`hello world`), nil)
	dst := map[string]string{}

	extracts := []request.Extract{
		{Variable: "x", Source: "body", Type: "regex", Expression: `token=([A-Z]+)`},
	}

	errs := ExtractAll(extracts, result, dst)
	require.NotNil(t, errs[0])
	assert.Contains(t, errs[0].Error(), "no match")
}

func TestExtractAll_UnknownSource(t *testing.T) {
	result := makeResult(200, nil, nil)
	dst := map[string]string{}

	extracts := []request.Extract{
		{Variable: "x", Source: "cookie", Type: "full"},
	}

	errs := ExtractAll(extracts, result, dst)
	require.NotNil(t, errs[0])
	assert.Contains(t, errs[0].Error(), "unknown source")
}

func TestExtractAll_JSONPathWithoutPrefix(t *testing.T) {
	result := makeResult(200, []byte(`{"name":"alice"}`), nil)
	dst := map[string]string{}

	// gjson-style path without "$." prefix
	extracts := []request.Extract{
		{Variable: "n", Source: "body", Type: "jsonpath", Expression: "name"},
	}

	errs := ExtractAll(extracts, result, dst)
	assert.Nil(t, errs[0])
	assert.Equal(t, "alice", dst["n"])
}

func TestExtractAll_RegexNoCapture(t *testing.T) {
	result := makeResult(200, []byte(`status: active`), nil)
	dst := map[string]string{}

	// No capture group — full match is returned.
	extracts := []request.Extract{
		{Variable: "s", Source: "body", Type: "regex", Expression: `status: \w+`},
	}

	errs := ExtractAll(extracts, result, dst)
	assert.Nil(t, errs[0])
	assert.Equal(t, "status: active", dst["s"])
}
