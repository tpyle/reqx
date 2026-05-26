# Tests and Assertions

Each request file can declare one or more `[[tests]]` blocks. After the response is received, reqx evaluates each assertion and reports whether it passed or failed. If any assertion fails, `reqx run` exits with code 1.

---

## Anatomy of a Test Block

```toml
[[tests]]
name       = "Human-readable label"
type       = "status_code"   # What to inspect
operator   = "eq"            # How to compare
value      = "200"           # Expected value (supports {{variables}})
# Additional fields depending on type:
# expression = "$.user.id"  # For jsonpath type
# header     = "Content-Type"  # For header type
```

---

## Test Types

### `status_code`

Compares the HTTP response status code (or `200` for successful gRPC calls).

```toml
[[tests]]
name     = "Returns 200"
type     = "status_code"
operator = "eq"
value    = "200"

[[tests]]
name     = "Not a server error"
type     = "status_code"
operator = "lt"
value    = "500"
```

### `jsonpath`

Evaluates a [gjson](https://github.com/tidwall/gjson) path expression against the JSON response body. For gRPC responses the body is automatically transcoded to JSON.

```toml
[[tests]]
name       = "User ID is present"
type       = "jsonpath"
operator   = "exists"
expression = "$.user.id"

[[tests]]
name       = "Username matches"
type       = "jsonpath"
operator   = "eq"
expression = "$.user.name"
value      = "alice"

[[tests]]
name       = "No GraphQL errors"
type       = "jsonpath"
operator   = "not_exists"
expression = "$.errors"
```

The `expression` field accepts:
- Standard `$.field.nested` dot-path syntax
- Bare paths without the `$.` prefix (e.g. `user.name`)
- gjson array indexing: `users.0.name`, `users.#.name`

### `header`

Inspects a response header value. The `header` field names the header; comparison is case-insensitive.

```toml
[[tests]]
name     = "Content-Type is JSON"
type     = "header"
operator = "contains"
header   = "Content-Type"
value    = "application/json"

[[tests]]
name     = "Rate limit header present"
type     = "header"
operator = "exists"
header   = "X-RateLimit-Remaining"
```

### `body_contains`

Checks whether the response body (as a raw string) contains a substring. Useful for non-JSON responses.

```toml
[[tests]]
name  = "Body has welcome message"
type  = "body_contains"
value = "Welcome"
```

### `body_regex`

Tests whether the response body matches a regular expression.

```toml
[[tests]]
name  = "Body has UUID"
type  = "body_regex"
value = '[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}'
```

### `duration_ms`

Compares the total round-trip time of the request in milliseconds.

```toml
[[tests]]
name     = "Response under 500ms"
type     = "duration_ms"
operator = "lte"
value    = "500"
```

---

## Operators

| Operator | Meaning | Numeric? | String? |
|---|---|---|---|
| `eq` | Equal | ✓ | ✓ |
| `ne` | Not equal | ✓ | ✓ |
| `gt` | Greater than | ✓ | — |
| `lt` | Less than | ✓ | — |
| `gte` | Greater than or equal | ✓ | — |
| `lte` | Less than or equal | ✓ | — |
| `contains` | String contains substring | — | ✓ |
| `matches` | Matches a regular expression | — | ✓ |
| `exists` | Value is present | — | ✓ |
| `not_exists` | Value is absent | — | ✓ |

- `gt`, `lt`, `gte`, `lte` parse both the actual and expected values as floating-point numbers. Use them with `status_code`, `duration_ms`, or numeric `jsonpath` results.
- `exists` and `not_exists` do not use `value` — only the presence or absence of the field/header matters.

---

## Variable Substitution in `value`

The `value` field supports `{{variable}}` substitution, resolved from the active context at request time:

```toml
[[tests]]
name       = "ID matches what we sent"
type       = "jsonpath"
operator   = "eq"
expression = "$.id"
value      = "{{user_id}}"
```

---

## Failure Output

When a test fails, reqx prints the assertion name and a short reason:

```
  Tests
    [PASS] Returns 200
    [PASS] Content-Type is JSON
    [FAIL] User ID matches  -- expected eq "42", got "99"
    [FAIL] Response under 500ms  -- expected lte 500, got 1204
```

The exit code is 1 whenever any assertion fails.
