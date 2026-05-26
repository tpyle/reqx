package http

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/tpyle/reqx/internal/request"
)

const defaultTimeout = 30 * time.Second

// HTTPClient abstracts net/http.Client for testability.
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// Dispatcher implements request.Dispatcher for HTTP and HTTPS protocols.
type Dispatcher struct {
	client HTTPClient
}

// NewDispatcher creates a Dispatcher using the provided HTTPClient. If client
// is nil, a default *http.Client with a 30-second timeout is used.
func NewDispatcher(client HTTPClient) *Dispatcher {
	if client == nil {
		client = &http.Client{Timeout: defaultTimeout}
	}
	return &Dispatcher{client: client}
}

// Execute builds and sends an HTTP request described by req, with variables
// already substituted, and returns the response as a Result.
func (d *Dispatcher) Execute(ctx context.Context, req *request.RequestFile, _ map[string]string) (*request.Result, error) {
	cfg := req.HTTP
	if cfg == nil {
		return nil, fmt.Errorf("HTTP dispatcher: request has no [http] section")
	}

	bodyReader, contentType, err := buildBody(cfg.Body)
	if err != nil {
		return nil, fmt.Errorf("build request body: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, cfg.Method, cfg.URL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create HTTP request: %w", err)
	}

	// Set query parameters.
	if len(cfg.Query) > 0 {
		q := url.Values{}
		for k, v := range cfg.Query {
			q.Set(k, v)
		}
		httpReq.URL.RawQuery = q.Encode()
	}

	// Set headers from config, then override Content-Type from body if needed.
	for k, v := range cfg.Headers {
		httpReq.Header.Set(k, v)
	}
	if contentType != "" && httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", contentType)
	}

	start := time.Now()
	resp, err := d.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send HTTP request: %w", err)
	}
	defer resp.Body.Close()
	duration := time.Since(start)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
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
