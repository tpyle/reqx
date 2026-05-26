// Package grpc provides the gRPC protocol dispatcher for reqx.
package grpc

import (
	"encoding/json"
	"fmt"

	"github.com/jhump/protoreflect/dynamic"
	"google.golang.org/protobuf/proto"
)

// messageToJSON encodes a dynamic proto message to a JSON byte slice.
func messageToJSON(msg *dynamic.Message) ([]byte, error) {
	b, err := msg.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("marshal proto message to JSON: %w", err)
	}
	return b, nil
}

// jsonToMessage decodes JSON bytes into the given dynamic message. The
// message descriptor is already set on msg; only field values are populated.
func jsonToMessage(data []byte, msg *dynamic.Message) error {
	if err := msg.UnmarshalJSON(data); err != nil {
		return fmt.Errorf("unmarshal JSON into proto message: %w", err)
	}
	return nil
}

// mapToJSON serialises a map[string]any to JSON bytes, which can then be
// fed to jsonToMessage to populate a dynamic proto message.
func mapToJSON(m map[string]any) ([]byte, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("marshal map to JSON: %w", err)
	}
	return b, nil
}

// protoToBytes serialises a proto.Message to its wire encoding.
func protoToBytes(msg proto.Message) ([]byte, error) {
	b, err := proto.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("marshal proto message to wire format: %w", err)
	}
	return b, nil
}
