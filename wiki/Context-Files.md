# Context Files

A context file is a TOML file that holds a named set of variables. Requests read variables from the active context, and [extract rules](Variable-Extraction) write new values back to it after each response.

Context files are designed to be checked into source control (with sensitive values left empty or replaced by CI injection at runtime).

---

## Format

```toml
name        = "dev"
description = "Development environment"   # Optional

[vars]
base_url     = "https://api.dev.example.com"
grpc_host    = "grpc.dev.example.com:443"
username     = "dev-user"
password     = "dev-pass"

# Variables written at runtime by extract rules (initially empty):
access_token  = ""
user_id       = ""
```

All variable values are strings. reqx converts numeric and boolean values used in tests as needed at evaluation time.

---

## Using a Context

Pass a context file with the `--context` flag:

```sh
reqx run requests/login.toml --context contexts/dev.toml
reqx collection run collections/auth-flow.toml --context contexts/prod.toml
```

### Variable Priority

When the same variable is defined in multiple places, the last write wins:

1. Context file (`[vars]` section)
2. Collection step-level `[steps.vars]` overrides *(ephemeral — not persisted)*
3. `--var` command-line flags *(ephemeral — not persisted)*

CLI flags always take precedence over the context file.

---

## Runtime Persistence

After a request runs, any [extract rules](Variable-Extraction) that succeed write their values to the **in-memory** context. If the context was loaded from a file, reqx then writes it back to disk atomically (write to a temp file, rename into place) before the next step runs.

This means extracted values like access tokens are automatically available to subsequent requests in the same collection, and are still there the next time you run `reqx` against that context file.

---

## Multiple Environments

Create one context file per environment:

```
contexts/
├── dev.toml
├── staging.toml
└── prod.toml
```

Switch environments at the command line:

```sh
reqx collection run collections/smoke-test.toml --context contexts/staging.toml
```

---

## Context Commands

### Show all variables

```sh
reqx context show contexts/dev.toml
```

Output:

```
# dev
access_token                   = eyJhbGciOiJSUzI1NiJ9...
base_url                       = https://api.dev.example.com
password                       = dev-pass
username                       = dev-user
```

### Set a variable

```sh
reqx context set contexts/dev.toml access_token "eyJhbGciOiJSUzI1NiJ9..."
```

This is useful for injecting secrets from a CI secret store without putting them in the committed file.

---

## Security Notes

- Do not commit plaintext secrets (passwords, tokens) to source control. Leave those variables empty in the committed file and inject them via `reqx context set` or `--var` flags at runtime.
- Context files with secrets should be added to `.gitignore`.
- The `--var` flag accepts values from the shell environment, so you can write `--var password="$API_PASSWORD"` in CI pipelines.
