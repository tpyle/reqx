package request

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

// LoadRequest reads and parses a request TOML file from path. It returns an
// error if the file cannot be read, cannot be parsed, or contains an
// unrecognised protocol value.
func LoadRequest(path string) (*RequestFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read request file %q: %w", path, err)
	}

	var req RequestFile
	if _, err := toml.Decode(string(data), &req); err != nil {
		return nil, fmt.Errorf("parse request file %q: %w", path, err)
	}

	if err := validateRequest(&req, path); err != nil {
		return nil, err
	}

	return &req, nil
}

// validateRequest checks that the parsed request contains the minimum required
// fields for the declared protocol.
func validateRequest(req *RequestFile, path string) error {
	if req.Protocol == "" {
		return fmt.Errorf("request %q: missing required field \"protocol\"", path)
	}

	switch req.Protocol {
	case ProtocolHTTP, ProtocolHTTPS:
		if req.HTTP == nil {
			return fmt.Errorf("request %q: protocol %q requires an [http] section", path, req.Protocol)
		}
		if req.HTTP.URL == "" {
			return fmt.Errorf("request %q: [http] section is missing required field \"url\"", path)
		}
		if req.HTTP.Method == "" {
			return fmt.Errorf("request %q: [http] section is missing required field \"method\"", path)
		}
	case ProtocolGRPC:
		if req.GRPC == nil {
			return fmt.Errorf("request %q: protocol %q requires a [grpc] section", path, req.Protocol)
		}
		if req.GRPC.Address == "" {
			return fmt.Errorf("request %q: [grpc] section is missing required field \"address\"", path)
		}
		if req.GRPC.Service == "" {
			return fmt.Errorf("request %q: [grpc] section is missing required field \"service\"", path)
		}
		if req.GRPC.Method == "" {
			return fmt.Errorf("request %q: [grpc] section is missing required field \"method\"", path)
		}
	case ProtocolGraphQL:
		if req.GraphQL == nil {
			return fmt.Errorf("request %q: protocol %q requires a [graphql] section", path, req.Protocol)
		}
		if req.GraphQL.URL == "" {
			return fmt.Errorf("request %q: [graphql] section is missing required field \"url\"", path)
		}
		if req.GraphQL.Query.Body == "" {
			return fmt.Errorf("request %q: [graphql.query] section is missing required field \"body\"", path)
		}
	default:
		return fmt.Errorf("request %q: unknown protocol %q (must be one of: http, https, grpc, graphql)", path, req.Protocol)
	}

	return nil
}
