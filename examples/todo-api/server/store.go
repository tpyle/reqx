package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// User is a registered account that can authenticate and own todos.
type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	password string // never serialised
}

// Todo is a single task belonging to a user.
type Todo struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
	UserID    string `json:"user_id"`
}

// store is a thread-safe in-memory store for users, tokens, and todos.
type store struct {
	mu     sync.RWMutex
	users  map[string]*User  // username -> User
	tokens map[string]string // token -> userID
	todos  map[string]*Todo  // id -> Todo
	nextID atomic.Int64      // monotonically increasing ID counter
}

// newStore returns a store pre-seeded with two accounts.
func newStore() *store {
	s := &store{
		users:  make(map[string]*User),
		tokens: make(map[string]string),
		todos:  make(map[string]*Todo),
	}
	s.users["alice"] = &User{ID: "1", Username: "alice", password: "password123"}
	s.users["bob"] = &User{ID: "2", Username: "bob", password: "secret"}
	return s
}

// generateID returns the next sequential string ID.
func (s *store) generateID() string {
	return fmt.Sprintf("%d", s.nextID.Add(1))
}

// validateCredentials returns the User if username and password match, or nil.
func (s *store) validateCredentials(username, password string) *User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[username]
	if !ok || u.password != password {
		return nil
	}
	return u
}

// saveToken associates a token string with a user ID.
func (s *store) saveToken(token, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens[token] = userID
}

// deleteToken removes a token from the store.
func (s *store) deleteToken(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tokens, token)
}

// lookupToken returns the user for a token, or nil if not found.
func (s *store) lookupToken(token string) *User {
	s.mu.RLock()
	userID, ok := s.tokens[token]
	s.mu.RUnlock()
	if !ok {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.users {
		if u.ID == userID {
			return u
		}
	}
	return nil
}

// createTodo adds a new Todo owned by userID and returns it.
func (s *store) createTodo(title, userID string) *Todo {
	t := &Todo{
		ID:        s.generateID(),
		Title:     title,
		Completed: false,
		UserID:    userID,
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.todos[t.ID] = t
	return t
}

// getTodo returns the Todo with the given ID, or nil.
func (s *store) getTodo(id string) *Todo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.todos[id]
	if !ok {
		return nil
	}
	copy := *t
	return &copy
}

// listTodos returns all todos owned by userID.
func (s *store) listTodos(userID string) []Todo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Todo
	for _, t := range s.todos {
		if t.UserID == userID {
			out = append(out, *t)
		}
	}
	return out
}

// patchTodo applies partial updates to a todo. Only non-nil fields are changed.
// Returns the updated Todo, or nil if the ID does not exist.
func (s *store) patchTodo(id string, title *string, completed *bool) *Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.todos[id]
	if !ok {
		return nil
	}
	if title != nil {
		t.Title = *title
	}
	if completed != nil {
		t.Completed = *completed
	}
	copy := *t
	return &copy
}

// deleteTodo removes a todo by ID. Returns true if it existed.
func (s *store) deleteTodo(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.todos[id]
	if ok {
		delete(s.todos, id)
	}
	return ok
}
