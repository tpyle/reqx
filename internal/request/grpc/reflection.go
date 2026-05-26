package grpc

import (
	"context"
	"fmt"
	"strings"

	"github.com/jhump/protoreflect/desc"
	"github.com/jhump/protoreflect/grpcreflect"
	"google.golang.org/grpc"
	grpc_reflection "google.golang.org/grpc/reflection/grpc_reflection_v1alpha"
)

// reflectionClient wraps jhump's grpcreflect.Client to discover service and
// method descriptors from a live server using the gRPC reflection protocol.
type reflectionClient struct {
	rc *grpcreflect.Client
}

// newReflectionClient creates a reflection client over an existing gRPC connection.
func newReflectionClient(ctx context.Context, cc *grpc.ClientConn) *reflectionClient {
	stub := grpc_reflection.NewServerReflectionClient(cc)
	rc := grpcreflect.NewClient(ctx, stub)
	return &reflectionClient{rc: rc}
}

// resolveMethod returns the MethodDescriptor for the given fully-qualified
// service name and method name using server reflection. serviceName should be
// in the form "package.ServiceName" (e.g. "user.v1.UserService").
func (rc *reflectionClient) resolveMethod(serviceName, methodName string) (*desc.MethodDescriptor, error) {
	sd, err := rc.rc.FileContainingSymbol(serviceName)
	if err != nil {
		return nil, fmt.Errorf("reflection: resolve service %q: %w", serviceName, err)
	}

	// Strip the package prefix to get just the service name.
	parts := strings.Split(serviceName, ".")
	localName := parts[len(parts)-1]

	svc := sd.FindSymbol(serviceName)
	if svc == nil {
		// Try without package prefix in file-level lookup.
		for _, s := range sd.GetServices() {
			if s.GetName() == localName {
				md := s.FindMethodByName(methodName)
				if md == nil {
					return nil, fmt.Errorf("reflection: service %q has no method %q", serviceName, methodName)
				}
				return md, nil
			}
		}
		return nil, fmt.Errorf("reflection: service %q not found in file", serviceName)
	}

	sd2, ok := svc.(*desc.ServiceDescriptor)
	if !ok {
		return nil, fmt.Errorf("reflection: symbol %q is not a service", serviceName)
	}

	md := sd2.FindMethodByName(methodName)
	if md == nil {
		return nil, fmt.Errorf("reflection: service %q has no method %q", serviceName, methodName)
	}
	return md, nil
}

// close resets the reflection client's internal stream.
func (rc *reflectionClient) close() {
	rc.rc.Reset()
}
