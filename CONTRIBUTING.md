# Contributing to Vitals

Vitals is a Go command-line tool that checks whether a project's required tools and local services are available. Contributions of all kinds are welcome, including bug reports, feature ideas, documentation improvements, tests, and code. You do not need to be an experienced Go developer to help.

## Before contributing

Search [open issues](https://github.com/Inengs/vitals/issues) and [pull requests](https://github.com/Inengs/vitals/pulls) to see whether someone has already reported or started the work. For a major feature or an architectural change, open an issue first so the approach can be discussed.

For a bug, describe what you expected, what happened, and steps to reproduce it. Include your operating system and Go version when relevant. For an improvement, explain the problem it would solve and the behavior you have in mind. Please do not post exploitable security details publicly; see [Reporting security issues](#reporting-security-issues).

## Development setup

You need Git and the Go version declared in `go.mod` (Go 1.26.8). Check the [installation guide](docs/installation.md) for supported platforms. Clone the repository and enter its directory:

```sh
git clone https://github.com/Inengs/vitals.git
cd vitals
```

Download the Go module dependencies:

```sh
go mod download
```

## Project structure

- `cmd/vitals/` contains the command-line entry point and its tests.
- `internal/check/` implements the available environment and service checks.
- `internal/config/` handles configuration parsing and validation.
- `internal/fix/`, `internal/initcmd/`, `internal/report/`, and `internal/runner/` implement fixes, initialization, reporting, and check execution.
- `docs/` contains user guides and reference documentation.
- `.github/workflows/` contains the CI and release workflows.

## Making changes

1. Fork the repository on GitHub, then clone your fork and enter it:

   ```sh
   git clone https://github.com/YOUR-USERNAME/vitals.git
   cd vitals
   ```

2. Add the upstream repository as `upstream`:

   ```sh
   git remote add upstream https://github.com/Inengs/vitals.git
   ```

3. Create a descriptive branch:

   ```sh
   git switch -c fix/short-description
   ```

4. Make a focused change. Add or update tests for changed behavior and update documentation when needed.
5. Run the relevant checks listed under [Testing and quality checks](#testing-and-quality-checks).
6. Commit your work with a clear message, then push the branch:

   ```sh
   git add path/to/changed/files
   git commit -m "Describe the change"
   git push -u origin fix/short-description
   ```

7. Open a pull request from your fork's branch to `Inengs/vitals` on GitHub.

## Code guidelines

- Format Go code with `gofmt` and follow idiomatic Go naming and error handling.
- Prefer clear names and small functions with focused responsibilities.
- Respect context cancellation in operations that accept a `context.Context`.
- Keep changes compatible across the platforms supported by the project. Avoid platform-specific assumptions where possible.
- Avoid adding dependencies unless they are needed and their benefit is clear.
- Preserve existing behavior and compatibility where practical; call out intentional behavior changes in the pull request.

## Testing and quality checks

The CI workflow runs these checks for pull requests:

```sh
gofmt -l .
go test ./...
go vet ./...
go test -race ./...
```

`gofmt -l .` lists files that need formatting; it should print nothing. Format changed Go files with `gofmt -w path/to/file.go`.

CI also runs Staticcheck and govulncheck. Install the same versions used in CI and run them with:

```sh
go install honnef.co/go/tools/cmd/staticcheck@v0.8.2
"$(go env GOPATH)/bin/staticcheck" ./...
go install golang.org/x/vuln/cmd/govulncheck@v1.1.4
"$(go env GOPATH)/bin/govulncheck" ./...
```

New functionality should include appropriate tests. Run all checks before submitting a pull request when possible.

## Pull request guidelines

- Use a descriptive title and explain what changed and why.
- Link a related issue when one exists.
- Include tests for new or changed functionality and update docs when behavior changes.
- Keep the pull request focused on one topic rather than combining unrelated changes.

## Reporting security issues

Check the repository's [GitHub Security page](https://github.com/Inengs/vitals/security) for a private vulnerability reporting option. If no private reporting option is available, do not publicly disclose exploitable details; contact the maintainers through an appropriate non-public channel before sharing them.

## Questions and discussions

Use [GitHub Issues](https://github.com/Inengs/vitals/issues) for questions, bug reports, and improvement proposals. Check the repository page for a Discussions tab if you would like to start a broader discussion.
