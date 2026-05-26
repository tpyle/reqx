# reqx

**reqx** (pronounced "Rex") is a command-line API request runner. Write your HTTP, HTTPS, gRPC, and GraphQL requests as TOML files, check them into source control alongside your code, and run them from the terminal — individually or as chained collections.

It is designed to replace ad-hoc curl scripts and Postman collections for teams who prefer a code-first, version-controlled workflow.

## Features

- **TOML request files** — human-readable, diff-friendly, checked into source control
- **Four protocols** — HTTP/HTTPS, gRPC (server reflection or `.proto` file), and GraphQL
- **Variable contexts** — shared key-value stores that requests can read and write (e.g. store an access token from a login response)
- **Collections** — run an ordered sequence of requests that share a context
- **Assertions** — declare expected outcomes (status code, JSON path, headers, response time) and get a non-zero exit code on failure
- **Variable extraction** — pull values out of responses and persist them to the context file for the next request

## Installation

```sh
go install github.com/tpyle/reqx@latest
```

Requires Go 1.21 or later. The binary is placed in `$GOPATH/bin` (typically `$HOME/go/bin`).

To build from source:

```sh
git clone https://github.com/tpyle/reqx.git
cd reqx
go build -o reqx .
```

## Quick Start

```sh
# Run a single request
reqx run requests/get-user.toml --context contexts/dev.toml

# Override a variable at the command line
reqx run requests/login.toml --context contexts/dev.toml --var password=secret

# Run a collection (ordered sequence of requests sharing one context)
reqx collection run collections/auth-flow.toml

# Inspect or update a context file
reqx context show contexts/dev.toml
reqx context set contexts/dev.toml access_token "eyJhbGciOi..."
```

## Example Request File

```toml
name        = "Login"
description = "Authenticate and store access token"
protocol    = "http"

[http]
method = "POST"
url    = "{{base_url}}/auth/login"

[http.headers]
"Content-Type" = "application/json"

[http.body]
type = "json"

[http.body.json]
username = "{{username}}"
password = "{{password}}"

[[extracts]]
variable   = "token"
source     = "body"
type       = "jsonpath"
expression = "$.token"

[[tests]]
name     = "Returns 200"
type     = "status_code"
operator = "eq"
value    = "200"

[[tests]]
name       = "Token present"
type       = "jsonpath"
operator   = "exists"
expression = "$.token"
```

## Project Layout

There is no required directory structure, but this layout works well:

```
my-project/
├── contexts/
│   ├── dev.toml
│   ├── staging.toml
│   └── prod.toml
├── requests/
│   ├── auth/
│   │   ├── login.toml
│   │   └── refresh.toml
│   └── users/
│       └── get-user.toml
├── collections/
│   ├── auth-flow.toml
│   └── smoke-test.toml
└── protos/               # Only needed for gRPC proto-file mode
    └── user/v1/user.proto
```

Paths in collection and context files are resolved relative to the current working directory, so run `reqx` from the project root.

## Documentation

Full documentation is available in the [wiki](https://github.com/tpyle/reqx/wiki):

| Page | Description |
|---|---|
| [Installation](https://github.com/tpyle/reqx/wiki/Installation) | Build from source or install with `go install` |
| [Request Files](https://github.com/tpyle/reqx/wiki/Request-Files) | Full reference for HTTP, gRPC, and GraphQL request TOML format |
| [Context Files](https://github.com/tpyle/reqx/wiki/Context-Files) | Variable stores — loading, writing, and persisting values |
| [Collections](https://github.com/tpyle/reqx/wiki/Collections) | Running sequences of requests that share a context |
| [Tests and Assertions](https://github.com/tpyle/reqx/wiki/Tests-and-Assertions) | All assertion types and comparison operators |
| [Variable Extraction](https://github.com/tpyle/reqx/wiki/Variable-Extraction) | Extracting response values into context variables |
| [CLI Reference](https://github.com/tpyle/reqx/wiki/CLI-Reference) | Complete command and flag reference |
| [Examples](https://github.com/tpyle/reqx/wiki/Examples) | Real-world walkthroughs: auth flow, REST CRUD, GraphQL, gRPC |

A self-contained example with a live API server is in [`examples/todo-api/`](examples/todo-api/).

## License

MIT
