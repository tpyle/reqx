# Examples

This page walks through several real-world scenarios to show how the pieces fit together.

---

## 1. REST API Authentication Flow

The classic pattern: log in, receive a token, use it for subsequent requests.

### File layout

```
contexts/dev.toml
requests/auth/login.toml
requests/users/get-profile.toml
collections/auth-flow.toml
```

### `contexts/dev.toml`

```toml
name = "dev"

[vars]
base_url  = "https://api.example.com"
username  = "alice"
password  = "secret"
# Populated at runtime by the login step:
access_token = ""
user_id      = ""
```

### `requests/auth/login.toml`

```toml
name     = "Login"
protocol = "http"

[http]
method = "POST"
url    = "{{base_url}}/auth/login"

[http.body]
type = "json"

[http.body.json]
username = "{{username}}"
password = "{{password}}"

[[extracts]]
variable   = "access_token"
source     = "body"
type       = "jsonpath"
expression = "$.access_token"

[[extracts]]
variable   = "user_id"
source     = "body"
type       = "jsonpath"
expression = "$.user.id"

[[tests]]
name     = "Login succeeds"
type     = "status_code"
operator = "eq"
value    = "200"

[[tests]]
name       = "Token is present"
type       = "jsonpath"
operator   = "exists"
expression = "$.access_token"
```

### `requests/users/get-profile.toml`

```toml
name     = "Get Profile"
protocol = "http"

[http]
method = "GET"
url    = "{{base_url}}/users/{{user_id}}"

[http.headers]
Authorization = "Bearer {{access_token}}"

[[tests]]
name     = "Returns 200"
type     = "status_code"
operator = "eq"
value    = "200"

[[tests]]
name       = "Profile has email"
type       = "jsonpath"
operator   = "exists"
expression = "$.email"
```

### `collections/auth-flow.toml`

```toml
name    = "Auth Flow"
context = "contexts/dev.toml"

[[steps]]
request = "requests/auth/login.toml"
name    = "Login"

[[steps]]
request = "requests/users/get-profile.toml"
name    = "Fetch profile"
```

### Run it

```sh
reqx collection run collections/auth-flow.toml
```

The `access_token` and `user_id` extracted by the login step are automatically available to the profile step, and are persisted to `contexts/dev.toml` for future runs.

---

## 2. Testing a CRUD Endpoint

Demonstrate creating a resource, reading it back, and asserting the values round-trip correctly.

### `requests/posts/create-post.toml`

```toml
name     = "Create Post"
protocol = "http"

[http]
method = "POST"
url    = "{{base_url}}/posts"

[http.headers]
Authorization = "Bearer {{access_token}}"

[http.body]
type = "json"

[http.body.json]
title   = "Hello reqx"
content = "This is a test post."

[[extracts]]
variable   = "post_id"
source     = "body"
type       = "jsonpath"
expression = "$.id"

[[tests]]
name     = "Created"
type     = "status_code"
operator = "eq"
value    = "201"
```

### `requests/posts/get-post.toml`

```toml
name     = "Get Post"
protocol = "http"

[http]
method = "GET"
url    = "{{base_url}}/posts/{{post_id}}"

[http.headers]
Authorization = "Bearer {{access_token}}"

[[tests]]
name     = "OK"
type     = "status_code"
operator = "eq"
value    = "200"

[[tests]]
name       = "Title matches"
type       = "jsonpath"
operator   = "eq"
expression = "$.title"
value      = "Hello reqx"
```

### `collections/crud-flow.toml`

```toml
name    = "CRUD Flow"
context = "contexts/dev.toml"

[[steps]]
request = "requests/auth/login.toml"
name    = "Login"

[[steps]]
request = "requests/posts/create-post.toml"
name    = "Create post"

[[steps]]
request = "requests/posts/get-post.toml"
name    = "Verify post"
```

---

## 3. GraphQL Query

### `requests/graphql/get-user.toml`

```toml
name     = "Get User (GraphQL)"
protocol = "graphql"

[graphql]
url       = "{{base_url}}/graphql"
operation = "query"

[graphql.headers]
Authorization = "Bearer {{access_token}}"

[graphql.query]
body = """
query GetUser($id: ID!) {
  user(id: $id) {
    id
    name
    email
    roles
  }
}
"""

[graphql.variables]
id = "{{user_id}}"

[[tests]]
name       = "No errors"
type       = "jsonpath"
operator   = "not_exists"
expression = "$.errors"

[[tests]]
name       = "User returned"
type       = "jsonpath"
operator   = "exists"
expression = "$.data.user"

[[tests]]
name       = "Email is set"
type       = "jsonpath"
operator   = "exists"
expression = "$.data.user.email"
```

### Run it

```sh
reqx run requests/graphql/get-user.toml --context contexts/dev.toml
```

---

## 4. gRPC — Server Reflection Mode

Use this when the gRPC server has reflection enabled (common in development).

### `requests/grpc/get-order.toml`

```toml
name     = "Get Order"
protocol = "grpc"

[grpc]
address = "{{grpc_host}}"
service = "orders.v1.OrderService"
method  = "GetOrder"
use_tls = true

[grpc.metadata]
"authorization" = "Bearer {{access_token}}"

[grpc.message]
order_id = "{{order_id}}"

[[extracts]]
variable   = "order_status"
source     = "body"
type       = "jsonpath"
expression = "$.status"

[[tests]]
name       = "Order found"
type       = "jsonpath"
operator   = "exists"
expression = "$.order_id"

[[tests]]
name       = "Status is valid"
type       = "jsonpath"
operator   = "matches"
expression = "$.status"
value      = "^(PENDING|PROCESSING|COMPLETE|CANCELLED)$"
```

### `contexts/dev.toml` (gRPC additions)

```toml
[vars]
grpc_host = "grpc.dev.example.com:443"
order_id  = "ord-123"
```

### Run it

```sh
reqx run requests/grpc/get-order.toml --context contexts/dev.toml
```

---

## 5. gRPC — Proto File Mode

Use this when the server does not have reflection enabled, or when you want a fully offline schema.

### `requests/grpc/list-products.toml`

```toml
name     = "List Products"
protocol = "grpc"

[grpc]
address    = "{{grpc_host}}"
service    = "catalog.v1.ProductService"
method     = "ListProducts"
use_tls    = true
proto_file = "protos/catalog/v1/catalog.proto"

[grpc.metadata]
"authorization" = "Bearer {{access_token}}"

[grpc.message]
page_size = 10

[[tests]]
name       = "Products returned"
type       = "jsonpath"
operator   = "exists"
expression = "$.products"
```

The `proto_file` path is resolved relative to the current working directory.

---

## 6. CI Smoke Test with `--continue-on-failure`

Run all checks and see all failures at once instead of stopping at the first one.

### `collections/smoke-test.toml`

```toml
name    = "Smoke Test"
context = "contexts/staging.toml"

[[steps]]
request = "requests/health.toml"
name    = "Health check"

[[steps]]
request = "requests/auth/login.toml"
name    = "Auth"

[[steps]]
request = "requests/users/get-profile.toml"
name    = "Get profile"

[[steps]]
request = "requests/posts/list-posts.toml"
name    = "List posts"
```

### `.github/workflows/smoke.yml`

```yaml
- name: Run smoke tests
  run: |
    reqx context set contexts/staging.toml username "${{ secrets.STAGING_USER }}"
    reqx context set contexts/staging.toml password "${{ secrets.STAGING_PASS }}"
    reqx collection run collections/smoke-test.toml \
      --output json \
      --continue-on-failure
```

---

## 7. Chaining Across Multiple Collections

Because extracted values are persisted to the context file, you can run collections independently and they will pick up where the previous one left off.

```sh
# First run: login and store tokens
reqx collection run collections/auth-flow.toml --context contexts/dev.toml

# Second run: tokens are already in the context file
reqx collection run collections/data-setup.toml --context contexts/dev.toml
reqx collection run collections/smoke-test.toml --context contexts/dev.toml
```
