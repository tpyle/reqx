# Collections

A collection is an ordered list of request files that run in sequence, sharing a single variable context. Use collections to model multi-step workflows such as authentication flows, smoke test suites, or data-setup scripts.

---

## Format

```toml
name        = "Auth Flow"
description = "Login, fetch user profile, then refresh the token"

# Default context file. Override at the command line with --context.
context = "contexts/dev.toml"

[[steps]]
request = "requests/auth/login.toml"
name    = "Login"                     # Optional display name

[[steps]]
request = "requests/users/get-profile.toml"
name    = "Fetch profile"

[[steps]]
request = "requests/auth/refresh.toml"
name    = "Refresh token"

# Per-step variable overrides.
# These are merged on top of the shared context for this step only
# and are NOT written back to the context file afterward.
[steps.vars]
token_endpoint = "/auth/v2/refresh"
```

---

## How Context Flows Through Steps

1. reqx loads the context file (or creates an empty in-memory context if none is configured).
2. For each step, a variable snapshot is built: shared context vars → step-level `[steps.vars]` overrides → `--var` CLI flags.
3. The request runs using that snapshot.
4. Any `[[extracts]]` rules in the request file are evaluated against the response. Extracted values are written back to the **shared context** (not just the snapshot), so they are available to all subsequent steps.
5. The shared context is saved to disk before the next step runs.

This means a token extracted in step 1 is automatically available in step 2 with no manual wiring.

---

## Running a Collection

```sh
reqx collection run collections/auth-flow.toml
```

With a context override:

```sh
reqx collection run collections/auth-flow.toml --context contexts/staging.toml
```

With ad-hoc variable overrides:

```sh
reqx collection run collections/smoke-test.toml \
    --context contexts/dev.toml \
    --var username=ci-user \
    --var password="$CI_PASSWORD"
```

Continue running even if a step fails (default is to stop at the first failure):

```sh
reqx collection run collections/smoke-test.toml --continue-on-failure
```

---

## Output Formats

### Pretty (default)

```
reqx collection  collections/auth-flow.toml

  Step 1/3  Login  (requests/auth/login.toml)
    Status : 200  (143ms)
    Tests  : 3/3 passed

  Step 2/3  Fetch profile  (requests/users/get-profile.toml)
    Status : 200  (67ms)
    Tests  : 2/2 passed

  Step 3/3  Refresh token  (requests/auth/refresh.toml)
    Status : 200  (89ms)
    Tests  : 3/3 passed

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  Summary: 3/3 steps passed
```

### JSON

```sh
reqx collection run collections/auth-flow.toml --output json
```

```json
{
  "total": 3,
  "passed": 3,
  "failed": 0
}
```

### Silent

Produces no output; only the exit code indicates success or failure. Useful in CI scripts that manage their own output.

```sh
reqx collection run collections/smoke-test.toml --output silent && echo "OK"
```

---

## Exit Codes

| Code | Meaning |
|---|---|
| `0` | All steps passed all assertions |
| `1` | One or more steps failed an assertion, a network error occurred, or a required file was not found |

---

## Per-Step Variable Overrides

`[steps.vars]` injects variables for a single step without persisting them to the shared context:

```toml
[[steps]]
request = "requests/users/create-user.toml"
name    = "Create admin user"
[steps.vars]
role     = "admin"
username = "alice"
```

Even if the request extracts a value into `username`, only the extracted value is written back to the shared context — the override itself does not persist.

---

## Tips

- **Keep steps focused.** Each step should do one thing. A login step that also fetches a profile is harder to debug than two separate steps.
- **Name your steps.** The `name` field appears in output and error messages; it is much clearer than the file path alone.
- **Use `--continue-on-failure` in CI** to see all failures at once instead of stopping at the first one.
- **Chain collections** by having one collection's final step write a variable that another collection reads. Since values are persisted to the context file, they survive across separate `reqx` invocations.
