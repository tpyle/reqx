# CLI Reference

## Global

```
reqx [command] [flags]
```

reqx has no global flags other than `--help`. All configuration is done per-subcommand.

---

## `reqx run`

Execute a single request file.

```
reqx run <request-file> [flags]
```

### Flags

| Flag | Default | Description |
|---|---|---|
| `--context <file>` | — | Path to a context TOML file providing variables |
| `--var key=value` | — | Override or add a variable. Repeatable. |
| `--output <format>` | `pretty` | Output format: `pretty`, `json`, or `silent` |

### Exit Codes

| Code | Meaning |
|---|---|
| `0` | Request succeeded and all assertions passed |
| `1` | A network error occurred, a file could not be read, variable substitution failed, or at least one assertion failed |

### Examples

```sh
# Basic run
reqx run requests/get-user.toml

# With context
reqx run requests/get-user.toml --context contexts/dev.toml

# Override variables
reqx run requests/login.toml \
    --context contexts/dev.toml \
    --var username=alice \
    --var password=secret

# JSON output (useful for scripting)
reqx run requests/login.toml --context contexts/dev.toml --output json

# Silent — exit code only
reqx run requests/health-check.toml --output silent && echo "healthy"
```

---

## `reqx collection run`

Execute all steps in a collection file in order.

```
reqx collection run <collection-file> [flags]
```

### Flags

| Flag | Default | Description |
|---|---|---|
| `--context <file>` | — | Overrides the context path declared in the collection file |
| `--var key=value` | — | Override or add a variable. Applied to every step. Repeatable. |
| `--output <format>` | `pretty` | Output format: `pretty`, `json`, or `silent` |
| `--continue-on-failure` | `false` | Continue running remaining steps after a failure instead of stopping |

### Exit Codes

| Code | Meaning |
|---|---|
| `0` | All steps passed all assertions |
| `1` | One or more steps failed, or a fatal error occurred |

### Examples

```sh
# Basic collection run
reqx collection run collections/auth-flow.toml

# Override context
reqx collection run collections/smoke-test.toml --context contexts/prod.toml

# Inject CI credentials
reqx collection run collections/smoke-test.toml \
    --context contexts/staging.toml \
    --var username=ci-user \
    --var password="$CI_PASSWORD"

# Run all steps and report all failures
reqx collection run collections/full-suite.toml --continue-on-failure

# JSON output for CI parsing
reqx collection run collections/smoke-test.toml --output json
```

---

## `reqx context show`

Print all variables stored in a context file, sorted alphabetically.

```
reqx context show <context-file>
```

### Example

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

---

## `reqx context set`

Write a single variable into a context file and save it. Creates the variable if it does not already exist; overwrites it if it does.

```
reqx context set <context-file> <key> <value>
```

### Examples

```sh
# Set a static value
reqx context set contexts/dev.toml base_url "https://api-v2.dev.example.com"

# Inject a secret from the environment
reqx context set contexts/staging.toml access_token "$STAGING_TOKEN"

# Clear a variable
reqx context set contexts/dev.toml access_token ""
```

---

## Output Formats

### `pretty`

Human-readable output with a summary at the end. This is the default.

```
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  reqx  requests/login.toml
  Protocol   : HTTP
  Status     : 200  (143ms)

  Extracts
    access_token         -> "eyJhbGciOi..."

  Tests
    [PASS] Returns 200
    [PASS] Token present
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

### `json`

Structured JSON output. The shape for `reqx run`:

```json
{
  "request": "requests/login.toml",
  "protocol": "http",
  "status_code": 200,
  "duration_ms": 143,
  "extracts": [
    { "variable": "access_token", "value": "eyJhbGciOi..." }
  ],
  "tests": [
    { "name": "Returns 200", "passed": true },
    { "name": "Token present", "passed": true }
  ]
}
```

For `reqx collection run`, a summary object is emitted at the end:

```json
{
  "total": 3,
  "passed": 3,
  "failed": 0
}
```

### `silent`

No output at all. Only the exit code indicates the result. Useful in CI steps where output is managed by a wrapper script.
