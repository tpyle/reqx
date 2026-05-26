# Variable Extraction

Extract rules pull values from a response and write them into the active context. This is how one request (e.g. login) can pass data to the next (e.g. fetch profile) without any manual copying.

---

## Anatomy of an Extract Block

```toml
[[extracts]]
variable   = "access_token"   # Context variable to write the value into
source     = "body"           # Where to look: body | header | status_code
type       = "jsonpath"       # How to extract: jsonpath | regex | full
expression = "$.token"        # The extraction expression
```

Extracts run after the response is received, before tests are evaluated. If an extract fails (path not found, regex no match) a warning is printed to stderr but the request is not considered failed — assertions determine success.

---

## Sources

### `body`

Extracts from the response body. Combine with a `type` of `jsonpath`, `regex`, or `full`.

### `header`

Extracts the value of a named response header. The `expression` field holds the header name (case-insensitive).

```toml
[[extracts]]
variable   = "request_id"
source     = "header"
type       = "full"
expression = "X-Request-Id"
```

### `status_code`

Captures the HTTP status code as a string.

```toml
[[extracts]]
variable = "last_status"
source   = "status_code"
type     = "full"
```

---

## Extraction Types

### `jsonpath`

Evaluates a [gjson](https://github.com/tidwall/gjson) path expression against the JSON response body and returns the matched value.

```toml
[[extracts]]
variable   = "access_token"
source     = "body"
type       = "jsonpath"
expression = "$.token"

[[extracts]]
variable   = "user_id"
source     = "body"
type       = "jsonpath"
expression = "$.user.id"

# Array index
[[extracts]]
variable   = "first_item_id"
source     = "body"
type       = "jsonpath"
expression = "$.items.0.id"
```

String values are returned as plain strings. Numeric and boolean values are returned as their JSON representation (e.g. `"42"`, `"true"`).

### `regex`

Applies a regular expression to the raw response body.

- If the pattern contains **one or more capture groups**, the **first capture group** is returned.
- If there are no capture groups, the **full match** is returned.

```toml
# With capture group
[[extracts]]
variable   = "session_id"
source     = "body"
type       = "regex"
expression = '"session_id"\s*:\s*"([^"]+)"'

# Without capture group — returns entire match
[[extracts]]
variable   = "version_line"
source     = "body"
type       = "regex"
expression = 'version: \S+'
```

### `full`

Returns the entire source value without further processing. For `body` source this is the complete response body as a string. Mainly useful for `header` and `status_code` sources.

```toml
[[extracts]]
variable   = "raw_body"
source     = "body"
type       = "full"
```

---

## Persistence

Extracted values are written to the in-memory context immediately. If the context was loaded from a file, reqx saves the updated context back to disk atomically (temp-file rename) before the next step in a collection runs.

This means that after:

```toml
# requests/login.toml
[[extracts]]
variable   = "access_token"
source     = "body"
type       = "jsonpath"
expression = "$.token"
```

…you can immediately reference `{{access_token}}` in any subsequent request in the same collection or in a later `reqx run` invocation using the same context file.

---

## Multiple Extracts

A single request file can declare any number of extract blocks:

```toml
[[extracts]]
variable   = "access_token"
source     = "body"
type       = "jsonpath"
expression = "$.access_token"

[[extracts]]
variable   = "refresh_token"
source     = "body"
type       = "jsonpath"
expression = "$.refresh_token"

[[extracts]]
variable   = "user_id"
source     = "body"
type       = "jsonpath"
expression = "$.user.id"

[[extracts]]
variable   = "server_version"
source     = "header"
type       = "full"
expression = "X-Server-Version"
```

---

## Error Handling

If an extract rule cannot find the target value (e.g. path not found, regex no match, header absent), a warning is printed to stderr and that variable retains its previous value. Other extract rules in the same request still run. The request itself is not marked as failed — only `[[tests]]` assertions determine failure.
