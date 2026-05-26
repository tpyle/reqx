package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ts is a test helper that starts an httptest.Server backed by a fresh server.
func ts(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(newServer().routes())
}

func doJSON(t *testing.T, srv *httptest.Server, method, path string, body any, token string) *http.Response {
	t.Helper()
	var buf *bytes.Buffer
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		buf = bytes.NewBuffer(b)
	} else {
		buf = &bytes.Buffer{}
	}
	req, err := http.NewRequest(method, srv.URL+path, buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	return resp
}

func decodeBody(t *testing.T, resp *http.Response, dst any) {
	t.Helper()
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
}

func TestLogin_Success(t *testing.T) {
	srv := ts(t)
	defer srv.Close()

	resp := doJSON(t, srv, "POST", "/auth/login", map[string]string{
		"username": "alice",
		"password": "password123",
	}, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var body map[string]any
	decodeBody(t, resp, &body)
	if body["token"] == "" {
		t.Error("expected non-empty token")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	srv := ts(t)
	defer srv.Close()

	resp := doJSON(t, srv, "POST", "/auth/login", map[string]string{
		"username": "alice",
		"password": "wrong",
	}, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestLogin_UnknownUser(t *testing.T) {
	srv := ts(t)
	defer srv.Close()

	resp := doJSON(t, srv, "POST", "/auth/login", map[string]string{
		"username": "nobody",
		"password": "x",
	}, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func login(t *testing.T, srv *httptest.Server, username, password string) string {
	t.Helper()
	resp := doJSON(t, srv, "POST", "/auth/login", map[string]string{
		"username": username,
		"password": password,
	}, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login failed with status %d", resp.StatusCode)
	}
	var body map[string]any
	decodeBody(t, resp, &body)
	token, ok := body["token"].(string)
	if !ok || token == "" {
		t.Fatal("token missing from login response")
	}
	return token
}

func TestTodos_RequiresAuth(t *testing.T) {
	srv := ts(t)
	defer srv.Close()

	for _, tc := range []struct{ method, path string }{
		{"GET", "/todos"},
		{"POST", "/todos"},
		{"GET", "/todos/1"},
		{"PATCH", "/todos/1"},
		{"DELETE", "/todos/1"},
	} {
		resp := doJSON(t, srv, tc.method, tc.path, nil, "")
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s %s: expected 401, got %d", tc.method, tc.path, resp.StatusCode)
		}
		resp.Body.Close()
	}
}

func TestTodos_CRUD(t *testing.T) {
	srv := ts(t)
	defer srv.Close()
	token := login(t, srv, "alice", "password123")

	// List — empty initially
	resp := doJSON(t, srv, "GET", "/todos", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list: expected 200, got %d", resp.StatusCode)
	}
	var listBody map[string]any
	decodeBody(t, resp, &listBody)
	todos := listBody["todos"].([]any)
	if len(todos) != 0 {
		t.Errorf("expected empty list, got %d", len(todos))
	}

	// Create
	resp = doJSON(t, srv, "POST", "/todos", map[string]string{"title": "Buy milk"}, token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d", resp.StatusCode)
	}
	var created map[string]any
	decodeBody(t, resp, &created)
	id := created["id"].(string)
	if created["title"] != "Buy milk" {
		t.Errorf("expected title 'Buy milk', got %v", created["title"])
	}
	if created["completed"] != false {
		t.Error("new todo should not be completed")
	}

	// Get
	resp = doJSON(t, srv, "GET", "/todos/"+id, nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get: expected 200, got %d", resp.StatusCode)
	}

	// Patch — mark complete
	resp = doJSON(t, srv, "PATCH", "/todos/"+id, map[string]any{"completed": true}, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("patch: expected 200, got %d", resp.StatusCode)
	}
	var patched map[string]any
	decodeBody(t, resp, &patched)
	if patched["completed"] != true {
		t.Errorf("expected completed=true, got %v", patched["completed"])
	}

	// Delete
	resp = doJSON(t, srv, "DELETE", "/todos/"+id, nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("delete: expected 200, got %d", resp.StatusCode)
	}

	// Get after delete — 404
	resp = doJSON(t, srv, "GET", "/todos/"+id, nil, token)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("get after delete: expected 404, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestTodos_IsolatedByUser(t *testing.T) {
	srv := ts(t)
	defer srv.Close()
	aliceToken := login(t, srv, "alice", "password123")
	bobToken := login(t, srv, "bob", "secret")

	// Alice creates a todo
	resp := doJSON(t, srv, "POST", "/todos", map[string]string{"title": "Alice's task"}, aliceToken)
	var created map[string]any
	decodeBody(t, resp, &created)
	id := created["id"].(string)

	// Bob cannot get Alice's todo
	resp = doJSON(t, srv, "GET", "/todos/"+id, nil, bobToken)
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// Bob's list should be empty
	resp = doJSON(t, srv, "GET", "/todos", nil, bobToken)
	var listBody map[string]any
	decodeBody(t, resp, &listBody)
	todos := listBody["todos"].([]any)
	if len(todos) != 0 {
		t.Errorf("bob should see 0 todos, got %d", len(todos))
	}
}

func TestTodos_Patch_TitleOnly(t *testing.T) {
	srv := ts(t)
	defer srv.Close()
	token := login(t, srv, "alice", "password123")

	resp := doJSON(t, srv, "POST", "/todos", map[string]string{"title": "Old title"}, token)
	var created map[string]any
	decodeBody(t, resp, &created)
	id := created["id"].(string)

	resp = doJSON(t, srv, "PATCH", "/todos/"+id, map[string]string{"title": "New title"}, token)
	var patched map[string]any
	decodeBody(t, resp, &patched)
	if patched["title"] != "New title" {
		t.Errorf("expected 'New title', got %v", patched["title"])
	}
	if patched["completed"] != false {
		t.Errorf("completed should still be false, got %v", patched["completed"])
	}
}

func TestLogout(t *testing.T) {
	srv := ts(t)
	defer srv.Close()
	token := login(t, srv, "alice", "password123")

	resp := doJSON(t, srv, "POST", "/auth/logout", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("logout: expected 200, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// Token should no longer work
	resp = doJSON(t, srv, "GET", "/todos", nil, token)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("after logout expected 401, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestCreateTodo_MissingTitle(t *testing.T) {
	srv := ts(t)
	defer srv.Close()
	token := login(t, srv, "alice", "password123")

	resp := doJSON(t, srv, "POST", "/todos", map[string]string{"title": "  "}, token)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}
