package http

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tpyle/reqx/internal/request"
)

func TestDispatcher_GET(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "value", r.URL.Query().Get("key"))
		assert.Equal(t, "Bearer token123", r.Header.Get("Authorization"))
		w.WriteHeader(200)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	d := NewDispatcher(nil)
	req := &request.RequestFile{
		Protocol: request.ProtocolHTTP,
		HTTP: &request.HTTPConfig{
			Method: "GET",
			URL:    srv.URL + "/test",
			Headers: map[string]string{
				"Authorization": "Bearer token123",
			},
			Query: map[string]string{"key": "value"},
		},
	}

	result, err := d.Execute(context.Background(), req, nil)
	require.NoError(t, err)
	assert.Equal(t, 200, result.StatusCode)
	assert.Equal(t, `{"ok":true}`, string(result.Body))
	assert.GreaterOrEqual(t, result.DurationMs, int64(0))
}

func TestDispatcher_POST_JSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		body, _ := io.ReadAll(r.Body)
		var data map[string]any
		require.NoError(t, json.Unmarshal(body, &data))
		assert.Equal(t, "alice", data["username"])

		w.WriteHeader(201)
		w.Write([]byte(`{"id":1}`))
	}))
	defer srv.Close()

	d := NewDispatcher(nil)
	req := &request.RequestFile{
		Protocol: request.ProtocolHTTP,
		HTTP: &request.HTTPConfig{
			Method: "POST",
			URL:    srv.URL + "/users",
			Body: &request.HTTPBody{
				Type: "json",
				JSON: map[string]any{"username": "alice"},
			},
		},
	}

	result, err := d.Execute(context.Background(), req, nil)
	require.NoError(t, err)
	assert.Equal(t, 201, result.StatusCode)
}

func TestDispatcher_POST_Form(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
		require.NoError(t, r.ParseForm())
		assert.Equal(t, "bar", r.FormValue("foo"))
		w.WriteHeader(200)
	}))
	defer srv.Close()

	d := NewDispatcher(nil)
	req := &request.RequestFile{
		Protocol: request.ProtocolHTTP,
		HTTP: &request.HTTPConfig{
			Method: "POST",
			URL:    srv.URL + "/form",
			Body: &request.HTTPBody{
				Type: "form",
				Form: map[string]string{"foo": "bar"},
			},
		},
	}

	result, err := d.Execute(context.Background(), req, nil)
	require.NoError(t, err)
	assert.Equal(t, 200, result.StatusCode)
}

func TestDispatcher_POST_Raw(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "text/plain", r.Header.Get("Content-Type"))
		body, _ := io.ReadAll(r.Body)
		assert.Equal(t, "hello world", string(body))
		w.WriteHeader(200)
	}))
	defer srv.Close()

	d := NewDispatcher(nil)
	req := &request.RequestFile{
		Protocol: request.ProtocolHTTP,
		HTTP: &request.HTTPConfig{
			Method: "POST",
			URL:    srv.URL + "/raw",
			Body: &request.HTTPBody{
				Type: "raw",
				Raw:  &request.RawBody{ContentType: "text/plain", Data: "hello world"},
			},
		},
	}

	result, err := d.Execute(context.Background(), req, nil)
	require.NoError(t, err)
	assert.Equal(t, 200, result.StatusCode)
}

func TestDispatcher_Headers_Preserved(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Content-Type set explicitly should not be overwritten by body builder
		assert.Equal(t, "application/json; charset=utf-8", r.Header.Get("Content-Type"))
		w.WriteHeader(200)
	}))
	defer srv.Close()

	d := NewDispatcher(nil)
	req := &request.RequestFile{
		Protocol: request.ProtocolHTTP,
		HTTP: &request.HTTPConfig{
			Method: "POST",
			URL:    srv.URL + "/",
			Headers: map[string]string{
				"Content-Type": "application/json; charset=utf-8",
			},
			Body: &request.HTTPBody{
				Type: "json",
				JSON: map[string]any{"x": 1},
			},
		},
	}
	result, err := d.Execute(context.Background(), req, nil)
	require.NoError(t, err)
	assert.Equal(t, 200, result.StatusCode)
}

func TestDispatcher_Error_BadURL(t *testing.T) {
	d := NewDispatcher(nil)
	req := &request.RequestFile{
		Protocol: request.ProtocolHTTP,
		HTTP: &request.HTTPConfig{
			Method: "GET",
			URL:    "://invalid-url",
		},
	}
	_, err := d.Execute(context.Background(), req, nil)
	require.Error(t, err)
}

func TestDispatcher_ResponseHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Custom", "test-value")
		w.WriteHeader(200)
	}))
	defer srv.Close()

	d := NewDispatcher(nil)
	req := &request.RequestFile{
		Protocol: request.ProtocolHTTP,
		HTTP:     &request.HTTPConfig{Method: "GET", URL: srv.URL},
	}

	result, err := d.Execute(context.Background(), req, nil)
	require.NoError(t, err)
	assert.Contains(t, result.Headers, "X-Custom")
	assert.Equal(t, "test-value", result.Headers["X-Custom"][0])
}
