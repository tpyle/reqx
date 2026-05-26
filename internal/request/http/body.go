// Package http provides the HTTP/HTTPS protocol dispatcher for reqx.
package http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/tpyle/reqx/internal/request"
)

// buildBody constructs the HTTP request body and returns the reader, content
// type header value, and any error. If the body config is nil or type is
// "none" it returns a nil reader and empty content type.
func buildBody(body *request.HTTPBody) (io.Reader, string, error) {
	if body == nil || body.Type == "" || body.Type == "none" {
		return nil, "", nil
	}

	switch body.Type {
	case "json":
		return buildJSONBody(body.JSON)
	case "form":
		return buildFormBody(body.Form)
	case "raw":
		return buildRawBody(body.Raw)
	default:
		return nil, "", fmt.Errorf("unknown body type %q (must be one of: none, json, form, raw)", body.Type)
	}
}

func buildJSONBody(data map[string]any) (io.Reader, string, error) {
	if data == nil {
		return bytes.NewReader([]byte("{}")), "application/json", nil
	}
	b, err := json.Marshal(data)
	if err != nil {
		return nil, "", fmt.Errorf("marshal JSON body: %w", err)
	}
	return bytes.NewReader(b), "application/json", nil
}

func buildFormBody(data map[string]string) (io.Reader, string, error) {
	if data == nil {
		return strings.NewReader(""), "application/x-www-form-urlencoded", nil
	}
	form := url.Values{}
	for k, v := range data {
		form.Set(k, v)
	}
	return strings.NewReader(form.Encode()), "application/x-www-form-urlencoded", nil
}

func buildRawBody(raw *request.RawBody) (io.Reader, string, error) {
	if raw == nil {
		return nil, "", nil
	}
	return strings.NewReader(raw.Data), raw.ContentType, nil
}
