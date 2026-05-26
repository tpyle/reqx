package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
)

// server holds the shared store and implements all HTTP handlers.
type server struct {
	store *store
}

// newServer constructs a server backed by a fresh store.
func newServer() *server {
	return &server{store: newStore()}
}

// routes registers all HTTP routes on mux and returns it. Using a separate
// method makes it easy to create a test server without starting a listener.
func (s *server) routes() http.Handler {
	mux := http.NewServeMux()

	// Auth
	mux.HandleFunc("POST /auth/login", s.handleLogin)
	mux.HandleFunc("POST /auth/logout", s.requireAuth(s.handleLogout))

	// Todos (all require authentication)
	mux.HandleFunc("GET /todos", s.requireAuth(s.handleListTodos))
	mux.HandleFunc("POST /todos", s.requireAuth(s.handleCreateTodo))
	mux.HandleFunc("GET /todos/{id}", s.requireAuth(s.handleGetTodo))
	mux.HandleFunc("PATCH /todos/{id}", s.requireAuth(s.handlePatchTodo))
	mux.HandleFunc("DELETE /todos/{id}", s.requireAuth(s.handleDeleteTodo))

	return mux
}

// --- Middleware ---

// requireAuth wraps h with bearer-token authentication. The resolved *User is
// stored in the request context so handlers can access it.
func (s *server) requireAuth(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)
		if token == "" {
			writeError(w, http.StatusUnauthorized, "missing Authorization header")
			return
		}
		u := s.store.lookupToken(token)
		if u == nil {
			writeError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		// Attach user to context so handlers can read it without re-validating.
		r = r.WithContext(withUser(r.Context(), u))
		h(w, r)
	}
}

// bearerToken extracts the token from an "Authorization: Bearer <token>" header.
func bearerToken(r *http.Request) string {
	v := r.Header.Get("Authorization")
	if !strings.HasPrefix(v, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(v, "Bearer ")
}

// --- Auth handlers ---

// handleLogin validates credentials and issues a session token.
//
// POST /auth/login
// Body: {"username": "alice", "password": "password123"}
// Response 200: {"token": "...", "user": {"id": "1", "username": "alice"}}
// Response 400: malformed body
// Response 401: invalid credentials
func (s *server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Username == "" || body.Password == "" {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	u := s.store.validateCredentials(body.Username, body.Password)
	if u == nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	token := generateToken()
	s.store.saveToken(token, u.ID)

	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  u,
	})
}

// handleLogout invalidates the caller's session token.
//
// POST /auth/logout
// Headers: Authorization: Bearer <token>
// Response 200: {"ok": true}
func (s *server) handleLogout(w http.ResponseWriter, r *http.Request) {
	token := bearerToken(r)
	s.store.deleteToken(token)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// --- Todo handlers ---

// handleListTodos returns all todos owned by the authenticated user.
//
// GET /todos
// Headers: Authorization: Bearer <token>
// Response 200: {"todos": [...]}
func (s *server) handleListTodos(w http.ResponseWriter, r *http.Request) {
	u := userFromContext(r.Context())
	todos := s.store.listTodos(u.ID)
	if todos == nil {
		todos = []Todo{} // return [] not null
	}
	writeJSON(w, http.StatusOK, map[string]any{"todos": todos})
}

// handleCreateTodo creates a new todo for the authenticated user.
//
// POST /todos
// Headers: Authorization: Bearer <token>
// Body: {"title": "Buy milk"}
// Response 201: {"id": "1", "title": "Buy milk", "completed": false, "user_id": "1"}
// Response 400: missing or blank title
func (s *server) handleCreateTodo(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title string `json:"title"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if strings.TrimSpace(body.Title) == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}

	u := userFromContext(r.Context())
	t := s.store.createTodo(body.Title, u.ID)
	writeJSON(w, http.StatusCreated, t)
}

// handleGetTodo returns a single todo by ID.
//
// GET /todos/{id}
// Headers: Authorization: Bearer <token>
// Response 200: {"id": "...", ...}
// Response 403: todo belongs to another user
// Response 404: not found
func (s *server) handleGetTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t := s.store.getTodo(id)
	if t == nil {
		writeError(w, http.StatusNotFound, "todo not found")
		return
	}
	u := userFromContext(r.Context())
	if t.UserID != u.ID {
		writeError(w, http.StatusForbidden, "todo belongs to another user")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// handlePatchTodo applies partial updates to a todo.
//
// PATCH /todos/{id}
// Headers: Authorization: Bearer <token>
// Body: {"completed": true}  (all fields optional)
// Response 200: updated todo
// Response 403: todo belongs to another user
// Response 404: not found
func (s *server) handlePatchTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	existing := s.store.getTodo(id)
	if existing == nil {
		writeError(w, http.StatusNotFound, "todo not found")
		return
	}
	u := userFromContext(r.Context())
	if existing.UserID != u.ID {
		writeError(w, http.StatusForbidden, "todo belongs to another user")
		return
	}

	// Use a map to distinguish "field absent" from "field set to zero value".
	var body map[string]json.RawMessage
	if !decodeJSON(w, r, &body) {
		return
	}

	var title *string
	var completed *bool

	if raw, ok := body["title"]; ok {
		var v string
		if err := json.Unmarshal(raw, &v); err != nil {
			writeError(w, http.StatusBadRequest, "title must be a string")
			return
		}
		title = &v
	}
	if raw, ok := body["completed"]; ok {
		var v bool
		if err := json.Unmarshal(raw, &v); err != nil {
			writeError(w, http.StatusBadRequest, "completed must be a boolean")
			return
		}
		completed = &v
	}

	updated := s.store.patchTodo(id, title, completed)
	writeJSON(w, http.StatusOK, updated)
}

// handleDeleteTodo removes a todo by ID.
//
// DELETE /todos/{id}
// Headers: Authorization: Bearer <token>
// Response 200: {"deleted": true, "id": "..."}
// Response 403: todo belongs to another user
// Response 404: not found
func (s *server) handleDeleteTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	existing := s.store.getTodo(id)
	if existing == nil {
		writeError(w, http.StatusNotFound, "todo not found")
		return
	}
	u := userFromContext(r.Context())
	if existing.UserID != u.ID {
		writeError(w, http.StatusForbidden, "todo belongs to another user")
		return
	}
	s.store.deleteTodo(id)
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}

// --- Helpers ---

// writeJSON encodes v as JSON and writes it to w with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}

// writeError writes a JSON error body.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// decodeJSON decodes the request body into dst. Returns false and writes a 400
// if the body is malformed; callers should return immediately when false.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "malformed JSON body: "+err.Error())
		return false
	}
	return true
}

// generateToken returns a cryptographically random 32-character hex string.
func generateToken() string {
	b := make([]byte, 16)
	rand.Read(b) //nolint:errcheck
	return hex.EncodeToString(b)
}
