# Changelog

## [Unreleased]

### Added

- `vitals --version` / `vitals version` prints the binary version (release builds inject it via ldflags; source builds report `dev`). Subcommand `--help` now exits `0`.
- Ctrl-C / SIGTERM cancels running checks promptly via a signal-aware context.
- Common per-check fields for every check type: `label` (display-name override in reports), `required: false` (downgrades failures to warnings), and `timeout` (per-check timeout, e.g. `"10s"` or seconds).
- New `http_reachable` check (`url`, optional `expect_status` as an exact code, range, or `2xx` class; HEAD with GET fallback, no redirect following), `directory_exists` check, `executable: true` option on `file_exists`, and a `version` constraint on `docker_running`.
- Config discovery: without `--config`, `vitals.yaml` is searched upward from the current directory and checks run relative to the config's directory.
- `LICENSE` (MIT) added to the repository.

### Changed

- Invalid configuration and CLI misuse now fail loudly (exit `3`) instead of passing silently: empty `checks` lists, unknown top-level or per-check fields, mistyped fields (e.g. unquoted numeric `version:`, non-list `version_args`), unknown `--only` type names, and unexpected positional arguments.
- `port_free` warns when it cannot determine the port state (DNS/timeout/unreachable) instead of passing; only a connection refusal counts as free.
- **Breaking:** JSON reports now carry a schema `version` field (currently `1`) and lowercase status values (`pass`/`warn`/`fail`, previously `Pass`/`Warn`/`Fail`).

### Fixed

- `command` checks now kill the shell's whole process group on timeout/cancellation (Unix), so backgrounded grandchildren no longer survive as orphans.

- `vitals fix` refuses a `copy_from` destination whose symlinked parent directory resolves outside the project.
- `vitals init` no longer duplicates `docker_running`/`port_free` entries, handles `ip:host:container` compose ports and long-syntax published ports, and emits compose services in deterministic order.
- `env_var` fix hint no longer ends with a dangling "in" when no example file is configured; text reports no longer uppercase result names (paths stay readable).

## [0.1.2][0.1.2] - 2026-12-21

### Changed

- Binary version checks now use tool-specific version arguments (including `go version`) and try common fallbacks; configured `version_args` still take precedence.
- `docker_running` checks now query and report the Docker server version, with shorter diagnostic output.

## Released

- **Added `vitals init`:** Detects common project files and generates a starter `vitals.yaml` configuration.
- **Added `vitals fix`:** Runs configured environment checks and prompts to apply available automatic fixes, then re-runs the checks.
- **Backward-incompatible:** usage and configuration errors now exit with code `3` instead of `2`. Exit code `2` now means checks completed with warnings and no failures. Update scripts that previously treated `2` as a CLI/configuration error.

[0.1.2]: https://github.com/Inengs/vitals/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/Inengs/vitals/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/Inengs/vitals/releases/tag/v0.1.0
