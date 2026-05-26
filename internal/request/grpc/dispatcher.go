package grpc

import (
	"context"
	"fmt"
	"time"

	"github.com/jhump/protoreflect/desc"
	"github.com/jhump/protoreflect/dynamic"
	"github.com/jhump/protoreflect/dynamic/grpcdynamic"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	"github.com/tpyle/reqx/internal/request"
)

// DialFunc is the function signature used to open a gRPC connection.
// It matches grpc.NewClient so it can be swapped in tests.
type DialFunc func(target string, opts ...grpc.DialOption) (*grpc.ClientConn, error)

// Dispatcher implements request.Dispatcher for the gRPC protocol.
// It supports two modes:
//   - Reflection mode (default): discovers service schema from the live server.
//   - Proto-file mode: parses a .proto file to obtain the schema.
type Dispatcher struct {
	dial DialFunc
}

// NewDispatcher creates a Dispatcher. If dial is nil, grpc.NewClient is used.
func NewDispatcher(dial DialFunc) *Dispatcher {
	if dial == nil {
		dial = grpc.NewClient
	}
	return &Dispatcher{dial: dial}
}

// Execute invokes the gRPC method described by req and returns the response
// as a JSON-encoded Result. Variables are expected to have already been
// substituted in req before Execute is called.
func (d *Dispatcher) Execute(ctx context.Context, req *request.RequestFile, _ map[string]string) (*request.Result, error) {
	cfg := req.GRPC
	if cfg == nil {
		return nil, fmt.Errorf("gRPC dispatcher: request has no [grpc] section")
	}

	opts, err := dialOptions(cfg)
	if err != nil {
		return nil, err
	}

	cc, err := d.dial(cfg.Address, opts...)
	if err != nil {
		return nil, fmt.Errorf("dial gRPC server %q: %w", cfg.Address, err)
	}
	defer cc.Close()

	md, err := d.resolveMethod(ctx, cc, cfg)
	if err != nil {
		return nil, err
	}

	reqMsg, err := buildRequestMessage(md.GetInputType(), cfg.Message)
	if err != nil {
		return nil, fmt.Errorf("build request message: %w", err)
	}

	outCtx := applyMetadata(ctx, cfg.Metadata)

	stub := grpcdynamic.NewStub(cc)
	start := time.Now()
	respMsg, err := stub.InvokeRpc(outCtx, md, reqMsg)
	if err != nil {
		return nil, fmt.Errorf("invoke RPC %q/%q: %w", cfg.Service, cfg.Method, err)
	}
	durationMs := time.Since(start).Milliseconds()

	body, err := messageToJSON(respMsg.(*dynamic.Message))
	if err != nil {
		return nil, err
	}

	return &request.Result{
		StatusCode:  200,
		Headers:     map[string][]string{},
		Body:        body,
		DurationMs:  durationMs,
		Protocol:    req.Protocol,
		RequestedAt: start,
	}, nil
}

// resolveMethod obtains the MethodDescriptor using proto-file mode if
// cfg.ProtoFile is set, otherwise falls back to server reflection.
func (d *Dispatcher) resolveMethod(ctx context.Context, cc *grpc.ClientConn, cfg *request.GRPCConfig) (*desc.MethodDescriptor, error) {
	if cfg.ProtoFile != "" {
		return resolveMethodFromProtoFile(cfg.ProtoFile, cfg.Service, cfg.Method, nil)
	}

	rc := newReflectionClient(ctx, cc)
	defer rc.close()
	return rc.resolveMethod(cfg.Service, cfg.Method)
}

// buildRequestMessage creates a dynamic proto message of the given descriptor
// type and populates it from the JSON-serialised map.
func buildRequestMessage(inputType *desc.MessageDescriptor, msg map[string]any) (*dynamic.Message, error) {
	dynMsg := dynamic.NewMessage(inputType)
	if len(msg) == 0 {
		return dynMsg, nil
	}

	jsonBytes, err := mapToJSON(msg)
	if err != nil {
		return nil, err
	}
	if err := jsonToMessage(jsonBytes, dynMsg); err != nil {
		return nil, err
	}
	return dynMsg, nil
}

// dialOptions builds grpc.DialOption list from the GRPCConfig.
func dialOptions(cfg *request.GRPCConfig) ([]grpc.DialOption, error) {
	if cfg.UseTLS {
		return []grpc.DialOption{grpc.WithTransportCredentials(credentials.NewTLS(nil))}, nil
	}
	return []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}, nil
}

// applyMetadata attaches gRPC metadata from the config map to ctx.
func applyMetadata(ctx context.Context, meta map[string]string) context.Context {
	if len(meta) == 0 {
		return ctx
	}
	md := metadata.New(meta)
	return metadata.NewOutgoingContext(ctx, md)
}
