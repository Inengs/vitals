# Usage

Run `vitals help` for the built-in summary, or `vitals <command> --help` for a subcommand's flags (both exit `0`). Commands are:

## `vitals init`

```sh
vitals init [--force] [--stdout] [--dir .]
```

Scans known top-level project files and creates `vitals.yaml` in `--dir`. It refuses to replace an existing file unless `--force` is set. `--stdout` prints the generated YAML instead of writing a file. Review generated configuration before use.

## `vitals check`

```sh
vitals check [--json] [--config vitals.yaml] [--only types] [--allow-exec]
```

`--json` writes a JSON report. `--config` selects a config path; without it, `vitals.yaml` is searched upward from the current directory and checks run relative to the config's directory. `--only` filters by comma-separated check type (unknown type names are an error), for example:

```sh
vitals check --only binary,port_free
```

Command checks are skipped by default. `--allow-exec` enables shell commands configured under `type: command`; use it only after reviewing and trusting the configuration.

JSON reports carry a schema `version` field (currently `1`) and lowercase status values (`pass`, `warn`, `fail`).

## `vitals fix`

```sh
vitals fix [--yes] [--config vitals.yaml] [--only types] [--allow-exec]
```

Checks first, applies the available `file_exists` copy fix when configured, then reruns checks and prints the final text report. Each fix is confirmed unless `--yes` is specified. In CI or with non-terminal stdin, `--yes` is required to avoid hanging or approving implicitly. Config discovery (searching upward for `vitals.yaml`) works as with `check`.

## `vitals list`

Prints all registered check types.

## `vitals --version`

Prints the vitals version (`vitals version` is equivalent). Source builds report `dev` unless a version is injected with `-ldflags "-X main.version=..."`, as release builds do.

## Exit codes

`0` means pass without warnings; `1` means at least one failure; `2` means warnings and no failures; `3` means usage, config, or internal error. A failure takes priority over warnings.
