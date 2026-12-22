# Configuration reference

Vitals reads `vitals.yaml` from the current directory by default. When `--config` is omitted, the file is searched upward from the current directory to the filesystem root, and checks then run relative to the directory containing the found config (so running from a subdirectory works). Use `vitals check --config PATH` or the corresponding `fix --config PATH` to select another file explicitly; relative paths then stay relative to the current directory. The top-level document contains a `checks` list. Each item has a `type` and fields accepted by that type's factory. Unknown top-level keys, unknown check fields, mistyped field values (for example an unquoted numeric `version:`), and an empty `checks` list are configuration errors (exit code 3) rather than being silently ignored.

## Common fields

Every check type accepts these fields in addition to its own:

| Field | Required | Details |
|---|---|---|
| `label` | no | Display name used in reports instead of the generated name; useful when several checks share a target (e.g. two `env_var` checks for the same variable in different files) |
| `required` | no | Boolean, default `true`. With `false`, a failing check is reported as a warning instead of a failure (affects the exit code) |
| `timeout` | no | Per-check timeout overriding the runner default: a duration string such as `"500ms"` or `"10s"`, or a number of seconds |

```yaml
- type: binary
  name: optional-tool
  label: Optional tool
  required: false
  timeout: 2s
```

## `binary`

Checks that an executable can be found on `PATH` and optionally meets a semantic version constraint.

| Field | Required | Details |
|---|---|---|
| `name` | yes | Executable name, non-empty string |
| `version` | no | Masterminds semver constraint, e.g. `">=1.22"` |
| `version_args` | no | List of strings passed to the executable; defaults to tool-specific arguments (e.g. `go version`), falling back to `--version`, `version`, `-version` |

Without `version`, presence on `PATH` passes. With a version constraint, Vitals runs the executable and extracts a version from combined output. Unrecognized output produces a warning. The executable is launched directly with argv, not through a shell.

```yaml
- type: binary
  name: go
  version: ">=1.22"
```

## `command`

Runs a shell command and passes when it exits successfully.

| Field | Required | Details |
|---|---|---|
| `run` | yes | Non-empty shell command string |

Commands execute through `sh -c` only when `vitals check --allow-exec` (or `vitals fix --allow-exec`) is passed; otherwise the check warns and skips. Review config before opting in: commands run with the user's permissions. Output is capped at 2048 bytes and checks have the runner's timeout.

```yaml
- type: command
  run: "test -f go.mod"
```

## `directory_exists`

Checks that `path` exists and is a directory.

| Field | Required | Details |
|---|---|---|
| `path` | yes | Path to check |

```yaml
- type: directory_exists
  path: node_modules
```

## `docker_running`

Checks that `docker` is on `PATH` and the daemon answers `docker version --format {{.Server.Version}}`.

| Field | Required | Details |
|---|---|---|
| `version` | no | Masterminds semver constraint on the reported server version, e.g. `">=24"`; unparseable server output warns, a mismatch fails |

```yaml
- type: docker_running
  version: ">=24"
```

## `env_var`

Checks whether a named variable is non-empty in the current process environment, or in an optional dotenv file.

| Field | Required | Details |
|---|---|---|
| `name` | yes | Environment variable name |
| `file` | no | dotenv file path to inspect if the process variable is unset/empty |
| `from` | no | Used in the missing-variable fix hint; does not load values from this path |

Values are not printed; results report presence and character count. A missing/unreadable file or absent variable yields a warning.

```yaml
- type: env_var
  name: DATABASE_URL
  file: .env
  from: .env.example
```

## `file_exists`

Checks that `path` exists and is not a directory.

| Field | Required | Details |
|---|---|---|
| `path` | yes | Path to check |
| `fix` | no | Shell command shown as a hint; does not provide an automatic fixer in the current implementation |
| `copy_from` | no | Source file copied to `path` by `vitals fix` when the destination is missing |
| `executable` | no | Boolean, default `false`; when true the file must also have an execute permission bit |

When both optional fields are present, `copy_from` is used for the fix hint and the built-in fixer. Copying requires relative paths, refuses overwrite, and creates the destination with mode `0600`. The source is limited to 1 MiB and must be a regular non-symlink file. The destination's existing parent directories are resolved through symlinks first; a destination that would land outside the project directory is refused.

```yaml
- type: file_exists
  path: .env
  copy_from: .env.example
```

## `http_reachable`

Sends a `HEAD` request to the URL (falling back to `GET` when the server answers 405 or 501) and passes when the status matches. Redirects are not followed; the redirect response itself is evaluated.

| Field | Required | Details |
|---|---|---|
| `url` | yes | `http://` or `https://` URL |
| `expect_status` | no | Expected status: an exact code (`200`), a range (`"200-299"`), or a class (`"2xx"`). Defaults to any status from 200 to 299; set `"200-399"` if a redirect response alone should pass |

```yaml
- type: http_reachable
  url: http://localhost:8080/healthz
  expect_status: "2xx"
```

## `port_free`

Attempts a TCP connection to the host and port. A successful connection means occupied/fail. A connection refusal means the port appears free/pass. Other errors (DNS failure, timeout, unreachable host) warn, because they say nothing about whether the port is in use.

| Field | Required | Details |
|---|---|---|
| `port` | yes | Integer from 1 through 65535 |
| `host` | no | Hostname or address; defaults to `localhost` |

```yaml
- type: port_free
  host: 127.0.0.1
  port: 5432
```

## `tcp_reachable`

Attempts a TCP connection and passes when it succeeds.

| Field | Required | Details |
|---|---|---|
| `host` | yes | Hostname or address |
| `port` | yes | Integer from 1 through 65535 |

The check uses a five-second dial timeout. Configured hosts may include private services reachable from the machine.

```yaml
- type: tcp_reachable
  host: localhost
  port: 5432
```
