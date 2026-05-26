// Package request provides TOML type definitions, loading, and protocol
// dispatching for reqx request files.
package request

import (
	"context"
	"time"
)

// Protocol identifies which transport layer a request uses.
type Protocol string

const (
	// ProtocolHTTP targets an HTTP endpoint (TLS determined by URL scheme).
	ProtocolHTTP Protocol = "http"
	// ProtocolHTTPS is an alias kept for user convenience; treated as HTTP.
	ProtocolHTTPS Protocol = "https"
	// ProtocolGRPC targets a gRPC server.
	ProtocolGRPC Protocol = "grpc"
	// ProtocolGraphQL targets a GraphQL endpoint over HTTP POST.
	ProtocolGraphQL Protocol = "graphql"
)

// RequestFile is the top-level struct for a request TOML file.
type RequestFile struct {
	Name        string          `toml:"name"`
	Description string          `toml:"description"`
	Protocol    Protocol        `toml:"protocol"`
	HTTP        *HTTPConfig     `toml:"http"`
	GRPC        *GRPCConfig     `toml:"grpc"`
	GraphQL     *GraphQLConfig  `toml:"graphql"`
	Extracts    []Extract       `toml:"extracts"`
	Tests       []TestSpec      `toml:"tests"`
}

// HTTPConfig holds HTTP/HTTPS-specific request configuration.
type HTTPConfig struct {
	Method  string            `toml:"method"`
	URL     string            `toml:"url"`
	Timeout string            `toml:"timeout"` // e.g. "30s"; defaults to 30s
	Headers map[string]string `toml:"headers"`
	Query   map[string]string `toml:"query"`
	Body    *HTTPBody         `toml:"body"`
}

// HTTPBody describes the request body type and its content.
type HTTPBody struct {
	// Type is one of: none, json, form, raw.
	Type string         `toml:"type"`
	JSON map[string]any `toml:"json"`
	Form map[string]string `toml:"form"`
	Raw  *RawBody       `toml:"raw"`
}

// RawBody carries a verbatim byte payload with an explicit Content-Type.
type RawBody struct {
	ContentType string `toml:"content_type"`
	Data        string `toml:"data"`
}

// GRPCConfig holds gRPC-specific request configuration.
type GRPCConfig struct {
	// Address is the gRPC server address in "host:port" form.
	Address   string            `toml:"address"`
	// Service is the fully-qualified service name, e.g. "user.v1.UserService".
	Service   string            `toml:"service"`
	// Method is the RPC method name, e.g. "GetUser".
	Method    string            `toml:"method"`
	// UseTLS controls whether TLS is used on the connection.
	UseTLS    bool              `toml:"use_tls"`
	// ProtoFile is an optional path to a .proto file. When empty, server
	// reflection is used to discover the service schema.
	ProtoFile string            `toml:"proto_file"`
	Metadata  map[string]string `toml:"metadata"`
	// Message is the request message body, expressed as a JSON-compatible map.
	// It will be transcoded to a protobuf message at invocation time.
	Message   map[string]any    `toml:"message"`
}

// GraphQLConfig holds GraphQL-specific request configuration.
type GraphQLConfig struct {
	URL       string            `toml:"url"`
	// Operation is "query" or "mutation".
	Operation string            `toml:"operation"`
	Headers   map[string]string `toml:"headers"`
	Query     GraphQLQuery      `toml:"query"`
	Variables map[string]any    `toml:"variables"`
}

// GraphQLQuery holds the raw GraphQL query string.
type GraphQLQuery struct {
	Body string `toml:"body"`
}

// Extract specifies a single variable-extraction rule that runs after a
// successful response.
type Extract struct {
	// Variable is the context variable name to write the extracted value into.
	Variable   string `toml:"variable"`
	// Source is where to extract from: "body", "header", or "status_code".
	Source     string `toml:"source"`
	// Type is the extraction strategy: "jsonpath", "regex", or "full".
	Type       string `toml:"type"`
	// Expression is the JSONPath expression, regex pattern, or header name,
	// depending on Type.
	Expression string `toml:"expression"`
}

// TestSpec specifies a single assertion to run against the response.
type TestSpec struct {
	// Name is a human-readable label for the assertion.
	Name string `toml:"name"`
	// Type is the assertion kind: "status_code", "jsonpath", "header",
	// "body_contains", "body_regex", or "duration_ms".
	Type string `toml:"type"`
	// Operator is the comparison: "eq", "ne", "gt", "lt", "gte", "lte",
	// "contains", "matches", "exists", or "not_exists".
	Operator string `toml:"operator"`
	// Value is the expected value (supports {{variable}} substitution).
	Value string `toml:"value"`
	// Expression is the JSONPath expression when Type is "jsonpath".
	Expression string `toml:"expression"`
	// Header is the header name when Type is "header".
	Header string `toml:"header"`
}

// Result holds the raw outcome of executing a request across all protocols.
type Result struct {
	StatusCode int
	Headers    map[string][]string
	// Body is the raw response body. For gRPC responses this is JSON-encoded.
	Body       []byte
	DurationMs int64
	Protocol   Protocol
	// RequestedAt is when the request was dispatched.
	RequestedAt time.Time
}

// Dispatcher is implemented by each protocol handler. Execute performs the
// request described by req, with all {{variable}} tokens already substituted
// using vars, and returns the response as a Result.
type Dispatcher interface {
	Execute(ctx context.Context, req *RequestFile, vars map[string]string) (*Result, error)
}
