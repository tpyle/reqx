# todo-api — reqx example

A self-contained example showing how to use reqx to test a real REST API.

The `server/` directory contains a simple in-memory Todo API written in Go
(stdlib only, no external dependencies). The rest of the directory contains
reqx contexts, request files, and collections that test it.

---

## Quick Start

### 1. Start the API server

```sh
cd server
go run .
# todo-api listening on :8080
# pre-seeded accounts: alice/password123  bob/secret
```

### 2. Run the smoke test

From the `todo-api/` directory (not `server/`):

```sh
reqx collection run collections/smoke-test.toml
```

Expected output:

```
reqx collection  collections/smoke-test.toml

  Step 1/7  Auth: login succeeds  (requests/auth/login.toml)
    Status : 200  (1ms)
    Tests  : 4/4 passed

  Step 2/7  Todos: list returns 200  (requests/todos/list-todos.toml)
    Status : 200  (0ms)
    Tests  : 3/3 passed

  ...

  Step 7/7  Auth: logout succeeds  (requests/auth/logout.toml)
    Status : 200  (0ms)
    Tests  : 2/2 passed

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  Summary: 7/7 steps passed
```

### 3. Try the other collections

```sh
# Full CRUD lifecycle (login → create → read → rename → complete → delete)
reqx collection run collections/crud-flow.toml

# Multi-user isolation (alice and bob cannot see each other's todos)
reqx collection run collections/multi-user-flow.toml
```

---

## Running Individual Requests

Every request file can also be run on its own. Most require a valid token in
the context, so run the login step first:

```sh
# Step 1: log in and store the token
reqx run requests/auth/login.toml --context contexts/local.toml

# Step 2: use the stored token in a subsequent request
reqx run requests/todos/list-todos.toml --context contexts/local.toml
```

Or inject the token at the command line without touching the context file:

```sh
reqx run requests/todos/list-todos.toml \
    --context contexts/local.toml \
    --var token="$(reqx run requests/auth/login.toml --context contexts/local.toml --output json | jq -r '.extracts[] | select(.variable=="token") | .value')"
```

---

## File Layout

```
todo-api/
├── server/                         # The API (go run .)
│   ├── main.go                     # Entry point and flag parsing
│   ├── server.go                   # HTTP handlers and middleware
│   ├── store.go                    # Thread-safe in-memory store
│   ├── context.go                  # Request-scoped user context
│   └── server_test.go              # Unit tests
│
├── contexts/
│   └── local.toml                  # Variables for the local server
│
├── requests/
│   ├── auth/
│   │   ├── login.toml              # POST /auth/login  → extracts token, user_id
│   │   └── logout.toml             # POST /auth/logout
│   └── todos/
│       ├── list-todos.toml         # GET  /todos
│       ├── create-todo.toml        # POST /todos       → extracts todo_id
│       ├── get-todo.toml           # GET  /todos/{id}
│       ├── rename-todo.toml        # PATCH /todos/{id} (title only)
│       ├── complete-todo.toml      # PATCH /todos/{id} (completed = true)
│       └── delete-todo.toml        # DELETE /todos/{id}
│
└── collections/
    ├── smoke-test.toml             # Fast health check (7 steps)
    ├── crud-flow.toml              # Full CRUD lifecycle (7 steps)
    └── multi-user-flow.toml        # User isolation check (6 steps)
```

---

## API Reference

All endpoints return `application/json`.

### Authentication

| Method | Path | Body | Response |
|---|---|---|---|
| POST | `/auth/login` | `{"username", "password"}` | `{"token", "user": {"id", "username"}}` |
| POST | `/auth/logout` | — | `{"ok": true}` |

Protected endpoints require `Authorization: Bearer <token>`.

### Todos

| Method | Path | Body | Response |
|---|---|---|---|
| GET | `/todos` | — | `{"todos": [...]}` |
| POST | `/todos` | `{"title"}` | Todo object (201) |
| GET | `/todos/{id}` | — | Todo object |
| PATCH | `/todos/{id}` | `{"title?", "completed?"}` | Updated todo |
| DELETE | `/todos/{id}` | — | `{"deleted": true, "id": "..."}` |

### Todo object

```json
{
  "id":        "1",
  "title":     "Buy milk",
  "completed": false,
  "user_id":   "1"
}
```

---

## What This Example Demonstrates

| reqx Feature | Where it appears |
|---|---|
| JSON request body | `create-todo.toml`, `login.toml`, `complete-todo.toml` |
| Bearer auth header | Every authenticated request |
| JSONPath extraction | `login.toml` (token, user_id), `create-todo.toml` (todo_id) |
| Status code assertions | Every request |
| JSONPath assertions (`exists`, `eq`) | Most requests |
| Header assertions | `list-todos.toml` |
| Boolean value in body | `complete-todo.toml` (`completed = true`) |
| Variable substitution in test values | `create-todo.toml` (`value = "{{todo_title}}"`) |
| Per-step variable overrides | `crud-flow.toml` (`[steps.vars]`) |
| Context flowing between steps | Token extracted in step 1 used in steps 2–7 |
| Multi-user context switching | `multi-user-flow.toml` (overrides username/password per step) |
