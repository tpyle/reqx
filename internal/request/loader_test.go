package request

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeTOML(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "req-*.toml")
	require.NoError(t, err)
	_, err = f.WriteString(content)
	require.NoError(t, err)
	require.NoError(t, f.Close())
	return f.Name()
}

func TestLoadRequest_HTTP(t *testing.T) {
	path := writeTOML(t, `
name     = "Test HTTP"
protocol = "http"

[http]
method = "GET"
url    = "https://example.com/api"

[http.headers]
Authorization = "Bearer token"

[http.query]
page = "1"
`)
	req, err := LoadRequest(path)
	require.NoError(t, err)
	assert.Equal(t, "Test HTTP", req.Name)
	assert.Equal(t, ProtocolHTTP, req.Protocol)
	require.NotNil(t, req.HTTP)
	assert.Equal(t, "GET", req.HTTP.Method)
	assert.Equal(t, "https://example.com/api", req.HTTP.URL)
	assert.Equal(t, "Bearer token", req.HTTP.Headers["Authorization"])
	assert.Equal(t, "1", req.HTTP.Query["page"])
}

func TestLoadRequest_GRPC(t *testing.T) {
	path := writeTOML(t, `
name     = "Test gRPC"
protocol = "grpc"

[grpc]
address = "localhost:9090"
service = "user.v1.UserService"
method  = "GetUser"
use_tls = false

[grpc.metadata]
authorization = "Bearer token"

[grpc.message]
id = "123"
`)
	req, err := LoadRequest(path)
	require.NoError(t, err)
	assert.Equal(t, ProtocolGRPC, req.Protocol)
	require.NotNil(t, req.GRPC)
	assert.Equal(t, "localhost:9090", req.GRPC.Address)
	assert.Equal(t, "user.v1.UserService", req.GRPC.Service)
	assert.Equal(t, "GetUser", req.GRPC.Method)
	assert.False(t, req.GRPC.UseTLS)
}

func TestLoadRequest_GraphQL(t *testing.T) {
	path := writeTOML(t, `
name     = "Test GraphQL"
protocol = "graphql"

[graphql]
url       = "https://api.example.com/graphql"
operation = "query"

[graphql.query]
body = "{ user { id name } }"

[graphql.variables]
id = "42"
`)
	req, err := LoadRequest(path)
	require.NoError(t, err)
	assert.Equal(t, ProtocolGraphQL, req.Protocol)
	require.NotNil(t, req.GraphQL)
	assert.Equal(t, "https://api.example.com/graphql", req.GraphQL.URL)
	assert.Equal(t, "{ user { id name } }", req.GraphQL.Query.Body)
}

func TestLoadRequest_Extracts(t *testing.T) {
	path := writeTOML(t, `
name     = "With extracts"
protocol = "http"

[http]
method = "GET"
url    = "https://example.com"

[[extracts]]
variable   = "token"
source     = "body"
type       = "jsonpath"
expression = "$.access_token"
`)
	req, err := LoadRequest(path)
	require.NoError(t, err)
	require.Len(t, req.Extracts, 1)
	assert.Equal(t, "token", req.Extracts[0].Variable)
	assert.Equal(t, "body", req.Extracts[0].Source)
	assert.Equal(t, "jsonpath", req.Extracts[0].Type)
	assert.Equal(t, "$.access_token", req.Extracts[0].Expression)
}

func TestLoadRequest_Tests(t *testing.T) {
	path := writeTOML(t, `
name     = "With tests"
protocol = "http"

[http]
method = "GET"
url    = "https://example.com"

[[tests]]
name     = "Returns 200"
type     = "status_code"
operator = "eq"
value    = "200"

[[tests]]
name       = "Has name"
type       = "jsonpath"
operator   = "exists"
expression = "$.name"
`)
	req, err := LoadRequest(path)
	require.NoError(t, err)
	require.Len(t, req.Tests, 2)
	assert.Equal(t, "Returns 200", req.Tests[0].Name)
	assert.Equal(t, "status_code", req.Tests[0].Type)
	assert.Equal(t, "Has name", req.Tests[1].Name)
}

func TestLoadRequest_Errors(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		_, err := LoadRequest("/does/not/exist.toml")
		require.Error(t, err)
	})

	t.Run("invalid TOML", func(t *testing.T) {
		path := writeTOML(t, "not valid ][[")
		_, err := LoadRequest(path)
		require.Error(t, err)
	})

	t.Run("missing protocol", func(t *testing.T) {
		path := writeTOML(t, `name = "no protocol"`)
		_, err := LoadRequest(path)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "protocol")
	})

	t.Run("unknown protocol", func(t *testing.T) {
		path := writeTOML(t, `
name     = "bad"
protocol = "websocket"
`)
		_, err := LoadRequest(path)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unknown protocol")
	})

	t.Run("http missing url", func(t *testing.T) {
		path := writeTOML(t, `
protocol = "http"
[http]
method = "GET"
`)
		_, err := LoadRequest(path)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "url")
	})

	t.Run("grpc missing address", func(t *testing.T) {
		path := writeTOML(t, `
protocol = "grpc"
[grpc]
service = "MyService"
method  = "MyMethod"
`)
		_, err := LoadRequest(path)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "address")
	})
}
