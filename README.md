# Vitals

Vitals is a command-line tool that checks whether a repository's required tools and local services are available on the current machine. It reads `vitals.yaml`, runs checks concurrently, and prints a text or JSON report with an exit status suitable for local use and CI.

## Features

- Checks for binaries, Docker, environment variables, files, directories, ports, and TCP/HTTP services.
- Optional command checks, disabled unless explicitly enabled with `--allow-exec`.
- Concurrent checks, text or JSON reports, and check-type filtering.
- `init` scaffolding and opt-in `fix` support for files configured with `copy_from`.

## Requirements and installation

Vitals requires a supported operating system and architecture listed in [installation](docs/installation.md). The module declares Go 1.26.8. Install from source with:

```sh
go install github.com/Inengs/vitals/cmd/vitals@latest
```

Prebuilt archives are published on the [GitHub Releases page](https://github.com/Inengs/vitals/releases) when releases are available. No specific published version is assumed here.

Alternatively, download a precompiled binary for macOS, Linux, or Windows. See the [Installation Guide](INSTALLATION.md) for platform-specific instructions.

## Quick start

From the root of your project:

```sh
vitals init
vitals check
```

Review and edit the generated `vitals.yaml` before running it. To apply configured safe file-copy fixes:

```sh
vitals fix --yes
```

Without `--yes`, `fix` asks for confirmation and requires interactive stdin. It refuses prompts in CI unless `--yes` is supplied. See [usage](docs/usage.md) and the [configuration reference](docs/configuration.md).

## Example configuration

```yaml
checks:
  - type: binary
    name: go
    version: ">=1.22"
  - type: docker_running
  - type: port_free
    port: 5432
  - type: env_var
    name: DATABASE_URL
    file: .env
    from: .env.example
  - type: file_exists
    path: .env
    copy_from: .env.example
```

Supported types and exact fields are documented in [docs/configuration.md](docs/configuration.md).

## Commands

- `vitals init [--force] [--stdout] [--dir .]` scans top-level project files and writes a starter config. Existing files are not replaced unless `--force` is used.
- `vitals check [--json] [--config path] [--only types] [--allow-exec]` runs configured checks. `--only` accepts comma-separated check type names.
- `vitals fix [--yes] [--config path] [--only types] [--allow-exec]` runs checks, applies available fixes, then checks again.
- `vitals list` prints registered check types.
- `vitals --version` prints the binary version.

For JSON output, use `vitals check --json`. Command checks execute shell code from the config and are skipped by default. Only pass `--allow-exec` after reviewing and trusting the repository's configuration; it runs configured commands as your user.

## Exit codes

| Code | Meaning |
|---:|---|
| 0 | All checks passed without warnings |
| 1 | One or more checks failed; takes priority over warnings |
| 2 | Warnings with no failures |
| 3 | Usage, configuration, or internal error |

Usage and configuration errors previously returned `2`; they now return `3`. This is a backward-incompatible change for scripts relying on the previous value. See [CHANGELOG.md](CHANGELOG.md).

## Development and contribution

The project uses Go modules. To work locally:

```sh
go test ./...
go vet ./...
go test -race ./...
```

Format Go changes with `gofmt`. Contributions should include tests for behavior changes. Vitals is licensed under the MIT License; see [LICENSE](LICENSE).

## Documentation

- [Installation](docs/installation.md)
- [Usage](docs/usage.md)
- [Configuration reference](docs/configuration.md)
- [CI and release verification](docs/release-security.md)

## CI and release integrity

Pull requests and pushes to `main` run formatting, tests, vet, race tests, Staticcheck, and govulncheck. Tagged releases are validated by building and checking the contents and checksums of all six configured platform archives before publication. The release workflow then signs archives/checksums with keyless Cosign and records GitHub provenance attestations. See [release verification instructions](docs/release-security.md) for commands and limitations. These workflows are configured to provide those checks; a release is only signed and attested after its tag workflow succeeds.
