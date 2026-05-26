# Request Files

Each request is a single TOML file. The top-level fields declare the protocol and metadata; a protocol-specific section (`[http]`, `[grpc]`, or `[graphql]`) carries the request details.

---

## Common Fields

```toml
name        = "Login"           # Human-readable label used in output
description = "Authenticate"   # Optional longer description
protocol    = "http"            # Required: http | https | grpc | graphql
```

`http` and `https` are treated identically — TLS is determined by the URL scheme, not the protocol field. Use whichever reads more naturally in context.

---

## HTTP / HTTPS

```toml
name     = "Get User"
protocol = "http"

[http]
method  = "GET"
url     = "{{base_url}}/users/{{user_id}}"
timeout = "30s"   # Optional. Defaults to 30s.

[http.headers]
Authorization = "Bearer {{access_token}}"
Accept        = "application/json"

[http.query]
include = "profile"
locale  = "en-US"
```

### Request Body

The `[http.body]` section is optional. Set `type` to one of `none`, `json`, `form`, or `raw`.

#### JSON Body

```toml
[http.body]
type = "json"

[http.body.json]
username = "{{username}}"
password = "{{password}}"
remember = true
```

The `[http.body.json]` table is serialised to JSON and sent with `Content-Type: application/json`. Any TOML value type (string, integer, boolean, array, nested table) is supported.

#### Form Body

```toml
[http.body]
type = "form"

[http.body.form]
grant_type = "password"
username   = "{{username}}"
password   = "{{password}}"
```

Sent as `application/x-www-form-urlencoded`.

#### Raw Body

```toml
[http.body]
type = "raw"

[http.body.raw]
content_type = "application/xml"
data         = "<root><id>{{user_id}}</id></root>"
```

---

## gRPC

```toml
name     = "Get User"
protocol = "grpc"

[grpc]
address = "{{grpc_host}}"           # host:port — no scheme
service = "user.v1.UserService"     # Fully-qualified service name
method  = "GetUser"                 # RPC method name
use_tls = true

# Optional. If set, the .proto file is parsed to discover the schema.
# If omitted, server reflection is used instead.
# proto_file = "protos/user/v1/user.proto"

[grpc.metadata]
"authorization" = "Bearer {{access_token}}"

# The request message body, expressed as JSON-compatible TOML.
# It is transcoded to a protobuf message at invocation time.
[grpc.message]
id = "{{user_id}}"
```

### Schema Discovery

reqx supports two modes for discovering the gRPC service schema:

| Mode | When used | Requirement |
|---|---|---|
| **Server reflection** | `proto_file` is not set | Server must enable the gRPC reflection service |
| **Proto-file** | `proto_file` points to a `.proto` file | The file must be on disk; imports are resolved from the same directory |

Reflection mode is more convenient during development; proto-file mode is more reliable in CI environments where the server may not be running.

---

## GraphQL

```toml
name     = "Get User"
protocol = "graphql"

[graphql]
url       = "{{base_url}}/graphql"
operation = "query"   # query | mutation (subscriptions are not supported)

[graphql.headers]
Authorization = "Bearer {{access_token}}"

[graphql.query]
body = """
query GetUser($id: ID!) {
  user(id: $id) {
    id
    name
    email
  }
}
"""

[graphql.variables]
id = "{{user_id}}"
```

The request is sent as `POST` with `Content-Type: application/json` and body:

```json
{
  "query": "...",
  "variables": { "id": "42" },
  "operationName": "query"
}
```

GraphQL errors returned in the `errors` field of the response are not treated as execution errors. Use a [test assertion](Tests-and-Assertions) on `$.errors` to detect them.

---

## Variable Substitution

Any string value in a request file can reference a context variable using `{{variable_name}}` syntax. Variables are resolved from the active context immediately before the request is dispatched.

```toml
url = "{{base_url}}/users/{{user_id}}"
```

If a referenced variable is not defined, reqx returns an error before making any network call.

See [Context Files](Context-Files) for how to define and manage variables.

---

## Extracts and Tests

Request files can also contain `[[extracts]]` and `[[tests]]` sections:

- **Extracts** — pull values from the response and write them to the context. See [Variable Extraction](Variable-Extraction).
- **Tests** — assert properties of the response. See [Tests and Assertions](Tests-and-Assertions).
