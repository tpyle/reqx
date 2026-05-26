# reqx

**reqx** is a command-line API request runner. Write your HTTP, HTTPS, gRPC, and GraphQL requests as TOML files, check them into source control alongside your code, and run them from the terminal — individually or as chained collections.

It is designed to replace ad-hoc curl scripts and Postman collections for teams who prefer a code-first, version-controlled workflow.

## Features

- **TOML request files** — human-readable, diff-friendly, checked into source control
- **Four protocols** — HTTP/HTTPS, gRPC (reflection or `.proto` file), and GraphQL
- **Variable contexts** — shared key-value stores that requests can read and write (e.g. store an access token from a login response)
- **Collections** — run an ordered sequence of requests that share a context
- **Assertions** — declare expected outcomes (status code, JSON path, headers, response time) and get a non-zero exit code when they fail
- **Variable extraction** — pull values out of responses and persist them to the context file for the next request

## Quick Start

```sh
# Run a single request
reqx run requests/get-user.toml --context contexts/dev.toml

# Override a variable at the command line
reqx run requests/login.toml --context contexts/dev.toml --var password=secret

# Run a collection (ordered sequence of requests sharing one context)
reqx collection run collections/auth-flow.toml

# Inspect a context file
reqx context show contexts/dev.toml

# Write a variable into a context file
reqx context set contexts/dev.toml access_token "eyJhbGciOi..."
```

## Documentation

| Page | Description |
|---|---|
| [Installation](Installation) | Build from source or install with `go install` |
| [Request Files](Request-Files) | Full reference for HTTP, gRPC, and GraphQL request TOML format |
| [Context Files](Context-Files) | Variable stores — loading, writing, and persisting values |
| [Collections](Collections) | Running sequences of requests that share a context |
| [Tests and Assertions](Tests-and-Assertions) | All assertion types and comparison operators |
| [Variable Extraction](Variable-Extraction) | Extracting response values into context variables |
| [CLI Reference](CLI-Reference) | Complete command and flag reference |
| [Examples](Examples) | Real-world walkthrough: auth flow, paginated REST, GraphQL, gRPC |

## Project Layout Convention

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
│       ├── get-user.toml
│       └── create-user.toml
├── collections/
│   ├── auth-flow.toml
│   └── smoke-test.toml
└── protos/               # Only needed for gRPC proto-file mode
    └── user/v1/user.proto
```

Paths in collection and context files are resolved relative to the current working directory, so run `reqx` from the project root.
