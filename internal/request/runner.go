package request

import (
	"context"
	"fmt"

	"github.com/tpyle/reqx/internal/template"
)

// RunRequest performs {{variable}} substitution on req using vars, selects
// the appropriate Dispatcher from the dispatchers map, executes the request,
// and returns the Result and the substituted RequestFile. Callers should use
// the returned RequestFile's Tests and Extracts fields (not the original
// req's) to ensure variable references in test values are resolved.
// If the protocol has no registered dispatcher an error is returned without
// making any network calls.
func RunRequest(ctx context.Context, req *RequestFile, vars map[string]string, dispatchers map[Protocol]Dispatcher) (*Result, *RequestFile, error) {
	d, ok := dispatchers[req.Protocol]
	if !ok {
		return nil, nil, fmt.Errorf("no dispatcher registered for protocol %q", req.Protocol)
	}

	substituted, err := substituteRequest(req, vars)
	if err != nil {
		return nil, nil, fmt.Errorf("variable substitution failed: %w", err)
	}

	result, err := d.Execute(ctx, substituted, vars)
	if err != nil {
		return nil, nil, fmt.Errorf("execute %q request: %w", req.Protocol, err)
	}
	return result, substituted, nil
}

// substituteRequest returns a shallow copy of req with all string fields that
// support {{variable}} tokens resolved against vars. Maps and slices are
// deep-copied so the original request is never mutated.
func substituteRequest(req *RequestFile, vars map[string]string) (*RequestFile, error) {
	out := *req // shallow copy

	switch req.Protocol {
	case ProtocolHTTP, ProtocolHTTPS:
		if req.HTTP != nil {
			h, err := substituteHTTP(req.HTTP, vars)
			if err != nil {
				return nil, err
			}
			out.HTTP = h
		}
	case ProtocolGRPC:
		if req.GRPC != nil {
			g, err := substituteGRPC(req.GRPC, vars)
			if err != nil {
				return nil, err
			}
			out.GRPC = g
		}
	case ProtocolGraphQL:
		if req.GraphQL != nil {
			gql, err := substituteGraphQL(req.GraphQL, vars)
			if err != nil {
				return nil, err
			}
			out.GraphQL = gql
		}
	}

	// Substitute variables in test assertion values.
	tests := make([]TestSpec, len(req.Tests))
	for i, ts := range req.Tests {
		v, err := template.Substitute(ts.Value, vars)
		if err != nil {
			return nil, fmt.Errorf("test %q value: %w", ts.Name, err)
		}
		tests[i] = ts
		tests[i].Value = v
	}
	out.Tests = tests

	return &out, nil
}

func substituteHTTP(h *HTTPConfig, vars map[string]string) (*HTTPConfig, error) {
	out := *h

	url, err := template.Substitute(h.URL, vars)
	if err != nil {
		return nil, fmt.Errorf("[http] url: %w", err)
	}
	out.URL = url

	headers, err := template.SubstituteMap(h.Headers, vars)
	if err != nil {
		return nil, fmt.Errorf("[http] headers: %w", err)
	}
	out.Headers = headers

	query, err := template.SubstituteMap(h.Query, vars)
	if err != nil {
		return nil, fmt.Errorf("[http] query: %w", err)
	}
	out.Query = query

	if h.Body != nil {
		body, err := substituteHTTPBody(h.Body, vars)
		if err != nil {
			return nil, err
		}
		out.Body = body
	}

	return &out, nil
}

func substituteHTTPBody(b *HTTPBody, vars map[string]string) (*HTTPBody, error) {
	out := *b

	if b.Form != nil {
		form, err := template.SubstituteMap(b.Form, vars)
		if err != nil {
			return nil, fmt.Errorf("[http.body] form: %w", err)
		}
		out.Form = form
	}

	if b.JSON != nil {
		resolved, err := substituteAnyMap(b.JSON, vars)
		if err != nil {
			return nil, fmt.Errorf("[http.body] json: %w", err)
		}
		out.JSON = resolved
	}

	if b.Raw != nil {
		raw := *b.Raw
		data, err := template.Substitute(b.Raw.Data, vars)
		if err != nil {
			return nil, fmt.Errorf("[http.body] raw data: %w", err)
		}
		raw.Data = data
		out.Raw = &raw
	}

	return &out, nil
}

func substituteGRPC(g *GRPCConfig, vars map[string]string) (*GRPCConfig, error) {
	out := *g

	addr, err := template.Substitute(g.Address, vars)
	if err != nil {
		return nil, fmt.Errorf("[grpc] address: %w", err)
	}
	out.Address = addr

	metadata, err := template.SubstituteMap(g.Metadata, vars)
	if err != nil {
		return nil, fmt.Errorf("[grpc] metadata: %w", err)
	}
	out.Metadata = metadata

	if g.Message != nil {
		msg, err := substituteAnyMap(g.Message, vars)
		if err != nil {
			return nil, fmt.Errorf("[grpc] message: %w", err)
		}
		out.Message = msg
	}

	return &out, nil
}

func substituteGraphQL(gql *GraphQLConfig, vars map[string]string) (*GraphQLConfig, error) {
	out := *gql

	u, err := template.Substitute(gql.URL, vars)
	if err != nil {
		return nil, fmt.Errorf("[graphql] url: %w", err)
	}
	out.URL = u

	headers, err := template.SubstituteMap(gql.Headers, vars)
	if err != nil {
		return nil, fmt.Errorf("[graphql] headers: %w", err)
	}
	out.Headers = headers

	query, err := template.Substitute(gql.Query.Body, vars)
	if err != nil {
		return nil, fmt.Errorf("[graphql] query body: %w", err)
	}
	out.Query = GraphQLQuery{Body: query}

	if gql.Variables != nil {
		resolved, err := substituteAnyMap(gql.Variables, vars)
		if err != nil {
			return nil, fmt.Errorf("[graphql] variables: %w", err)
		}
		out.Variables = resolved
	}

	return &out, nil
}

// substituteAnyMap recursively substitutes {{variables}} in string values of
// a map[string]any. Non-string values are passed through unchanged.
func substituteAnyMap(m map[string]any, vars map[string]string) (map[string]any, error) {
	out := make(map[string]any, len(m))
	for k, v := range m {
		switch val := v.(type) {
		case string:
			resolved, err := template.Substitute(val, vars)
			if err != nil {
				return nil, fmt.Errorf("key %q: %w", k, err)
			}
			out[k] = resolved
		case map[string]any:
			nested, err := substituteAnyMap(val, vars)
			if err != nil {
				return nil, fmt.Errorf("key %q: %w", k, err)
			}
			out[k] = nested
		default:
			out[k] = v
		}
	}
	return out, nil
}
