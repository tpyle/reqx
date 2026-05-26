package grpc

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/jhump/protoreflect/desc"
	"github.com/jhump/protoreflect/desc/protoparse"
	"github.com/jhump/protoreflect/dynamic"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/tpyle/reqx/internal/request"
)

// echoProto is a minimal proto file for the echo test service.
const echoProto = `syntax = "proto3";
package echo;
option go_package = "echo";

service EchoService {
  rpc Echo(EchoRequest) returns (EchoResponse);
}

message EchoRequest {
  string message = 1;
}

message EchoResponse {
  string message = 1;
}
`

// parseEchoProto parses echoProto from a temp directory and returns the file
// descriptor along with the path to the written file.
func parseEchoProto(t *testing.T) (*desc.FileDescriptor, string) {
	t.Helper()
	dir := t.TempDir()
	protoPath := filepath.Join(dir, "echo.proto")
	require.NoError(t, os.WriteFile(protoPath, []byte(echoProto), 0644))

	p := protoparse.Parser{ImportPaths: []string{dir}}
	fds, err := p.ParseFiles("echo.proto")
	require.NoError(t, err)
	require.NotEmpty(t, fds)
	return fds[0], protoPath
}

// startEchoServer starts an in-process gRPC server that handles
// echo.EchoService/Echo, echoing back the "message" field.
func startEchoServer(t *testing.T, fd *desc.FileDescriptor) string {
	t.Helper()

	reqMsgDesc := fd.FindSymbol("echo.EchoRequest").(*desc.MessageDescriptor)
	respMsgDesc := fd.FindSymbol("echo.EchoResponse").(*desc.MessageDescriptor)

	srv := grpc.NewServer()
	echoSD := &grpc.ServiceDesc{
		ServiceName: "echo.EchoService",
		HandlerType: (*interface{})(nil),
		Methods: []grpc.MethodDesc{
			{
				MethodName: "Echo",
				Handler: func(_ interface{}, ctx context.Context, dec func(interface{}) error, _ grpc.UnaryServerInterceptor) (interface{}, error) {
					dynReq := dynamic.NewMessage(reqMsgDesc)
					if err := dec(dynReq); err != nil {
						return nil, err
					}
					msg, _ := dynReq.TryGetFieldByName("message")
					dynResp := dynamic.NewMessage(respMsgDesc)
					dynResp.SetFieldByName("message", msg)
					return dynResp, nil
				},
			},
		},
		Streams: []grpc.StreamDesc{},
	}
	srv.RegisterService(echoSD, nil)

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go srv.Serve(lis)
	t.Cleanup(srv.GracefulStop)

	return lis.Addr().String()
}

func TestDispatcher_ProtoFile(t *testing.T) {
	fd, protoPath := parseEchoProto(t)
	addr := startEchoServer(t, fd)

	dialFn := func(target string, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
		return grpc.NewClient(target, opts...)
	}

	d := NewDispatcher(dialFn)
	req := &request.RequestFile{
		Protocol: request.ProtocolGRPC,
		GRPC: &request.GRPCConfig{
			Address:   addr,
			Service:   "echo.EchoService",
			Method:    "Echo",
			UseTLS:    false,
			ProtoFile: protoPath,
			Message:   map[string]any{"message": "hello world"},
		},
	}

	result, err := d.Execute(context.Background(), req, nil)
	require.NoError(t, err)
	assert.Equal(t, 200, result.StatusCode)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(result.Body, &resp))
	assert.Equal(t, "hello world", resp["message"])
}

func TestBuildRequestMessage_Empty(t *testing.T) {
	fd, _ := parseEchoProto(t)
	reqMsgDesc := fd.FindSymbol("echo.EchoRequest").(*desc.MessageDescriptor)
	msg, err := buildRequestMessage(reqMsgDesc, nil)
	require.NoError(t, err)
	assert.NotNil(t, msg)
}

func TestBuildRequestMessage_WithFields(t *testing.T) {
	fd, _ := parseEchoProto(t)
	reqMsgDesc := fd.FindSymbol("echo.EchoRequest").(*desc.MessageDescriptor)
	msg, err := buildRequestMessage(reqMsgDesc, map[string]any{"message": "test"})
	require.NoError(t, err)
	require.NotNil(t, msg)
	val, _ := msg.TryGetFieldByName("message")
	assert.Equal(t, "test", val)
}

func TestApplyMetadata(t *testing.T) {
	ctx := applyMetadata(context.Background(), map[string]string{"key": "value"})
	assert.NotNil(t, ctx)
}

func TestApplyMetadata_Empty(t *testing.T) {
	ctx := applyMetadata(context.Background(), nil)
	assert.NotNil(t, ctx)
}

func TestDialOptions_NoTLS(t *testing.T) {
	opts, err := dialOptions(&request.GRPCConfig{UseTLS: false})
	require.NoError(t, err)
	assert.NotEmpty(t, opts)
}

func TestDialOptions_TLS(t *testing.T) {
	opts, err := dialOptions(&request.GRPCConfig{UseTLS: true})
	require.NoError(t, err)
	assert.NotEmpty(t, opts)
}
