// Package graphql provides the GraphQL protocol dispatcher for reqx.
// GraphQL requests are sent as HTTP POST requests with a JSON body containing
// the query and variables fields.
package graphql

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/tpyle/reqx/internal/request"
)

// HTTPClient abstracts net/http.Client for testability.
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// Dispatcher implements request.Dispatcher for the GraphQL protocol.
type Dispatcher struct {
	client HTTPClient
}

// NewDispatcher creates a Dispatcher using the provided HTTPClient. If client
// is nil, a default *http.Client with a 30-second timeout is used.
func NewDispatcher(client HTTPClient) *Dispatcher {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	return &Dispatcher{client: client}
}

// graphqlBody is the JSON payload sent to a GraphQL endpoint.
type graphqlBody struct {
	Query         string         `json:"query"`
	Variables     map[string]any `json:"variables,omitempty"`
	OperationName string         `json:"operationName,omitempty"`
}

// Execute sends a GraphQL request and returns the result. The response body is
// always JSON. If the GraphQL server returns an errors field in the response,
// the result is still returned (callers can test for $.errors via assertions).
func (d *Dispatcher) Execute(ctx context.Context, req *request.RequestFile, _ map[string]string) (*request.Result, error) {
	cfg := req.GraphQL
	if cfg == nil {
		return nil, fmt.Errorf("GraphQL dispatcher: request has no [graphql] section")
	}

	payload := graphqlBody{
		Query:     cfg.Query.Body,
		Variables: cfg.Variables,
	}
	if cfg.Operation != "" {
		payload.OperationName = cfg.Operation
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal GraphQL payload: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.URL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create GraphQL HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	for k, v := range cfg.Headers {
		httpReq.Header.Set(k, v)
	}

	start := time.Now()
	resp, err := d.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send GraphQL request: %w", err)
	}
	defer resp.Body.Close()
	duration := time.Since(start)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read GraphQL response body: %w", err)
	}

	headers := make(map[string][]string)
	for k, vs := range resp.Header {
		headers[k] = vs
	}

	return &request.Result{
		StatusCode:  resp.StatusCode,
		Headers:     headers,
		Body:        body,
		DurationMs:  duration.Milliseconds(),
		Protocol:    req.Protocol,
		RequestedAt: start,
	}, nil
}
