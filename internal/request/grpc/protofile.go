package grpc

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jhump/protoreflect/desc"
	"github.com/jhump/protoreflect/desc/protoparse"
)

// resolveMethodFromProtoFile parses the given .proto file and returns the
// MethodDescriptor for the specified fully-qualified service and method names.
// importPaths is the list of directories to search for imported proto files;
// the directory containing protoFile is always added automatically.
func resolveMethodFromProtoFile(protoFile, serviceName, methodName string, importPaths []string) (*desc.MethodDescriptor, error) {
	if _, err := os.Stat(protoFile); err != nil {
		return nil, fmt.Errorf("proto file %q: %w", protoFile, err)
	}

	protoDir := filepath.Dir(protoFile)
	protoBase := filepath.Base(protoFile)

	// Build the import path list: the proto's own directory first.
	paths := []string{protoDir}
	paths = append(paths, importPaths...)

	p := protoparse.Parser{
		ImportPaths:           paths,
		InferImportPaths:      true,
		IncludeSourceCodeInfo: false,
	}

	fds, err := p.ParseFiles(protoBase)
	if err != nil {
		return nil, fmt.Errorf("parse proto file %q: %w", protoFile, err)
	}
	if len(fds) == 0 {
		return nil, fmt.Errorf("proto file %q: no file descriptors returned", protoFile)
	}

	fd := fds[0]

	// Try direct lookup by fully-qualified name.
	sym := fd.FindSymbol(serviceName)
	if sym != nil {
		sd, ok := sym.(*desc.ServiceDescriptor)
		if !ok {
			return nil, fmt.Errorf("symbol %q in proto is not a service", serviceName)
		}
		return findMethod(sd, serviceName, methodName)
	}

	// Fall back: search all services by unqualified name.
	localName := serviceName
	if idx := strings.LastIndex(serviceName, "."); idx >= 0 {
		localName = serviceName[idx+1:]
	}

	for _, sd := range fd.GetServices() {
		if sd.GetName() == localName || sd.GetFullyQualifiedName() == serviceName {
			return findMethod(sd, serviceName, methodName)
		}
	}

	return nil, fmt.Errorf("service %q not found in proto file %q", serviceName, protoFile)
}

func findMethod(sd *desc.ServiceDescriptor, serviceName, methodName string) (*desc.MethodDescriptor, error) {
	md := sd.FindMethodByName(methodName)
	if md == nil {
		return nil, fmt.Errorf("service %q has no method %q", serviceName, methodName)
	}
	return md, nil
}
