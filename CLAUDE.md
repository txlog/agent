# Txlog Agent

The Txlog Agent is a Go CLI for RHEL 8 or later. It reads the DNF transaction
history and sends it to a Txlog Server. The agent does not support EL7 or yum.

The main flow is `txlog build`:

1. Get from the server the IDs of the transactions that it has.
2. Read the local DNF history.
3. Send the missing transactions (or all transactions, with `--force`).
4. Send an execution report.

## Commands

```bash
make build    # bin/txlog (static, CGO off, version from .version)
make fmt      # go fmt ./...
make vet      # go vet ./...
go test ./...
make man      # man/txlog.1.md to man/txlog.1.gz (pandoc is necessary)
make rpm      # nfpm is necessary
go run main.go build --config /path/to/txlog.yaml
```

The `.version` file is the only source of the version. The version format is
CalVer, `YY.0M.PATCH`: the year, the month with two digits, and a patch number
that starts at 0 each month (for example, `27.01.0`). Versions before 26.12.0
use SemVer. The `nfpm.yaml` file is the only definition of the RPM package.

## Writing Rules

Write all project text in English, in ASD-STE100 (Simplified Technical English)
style. This includes the documentation, the README, the man page, this file, the
code comments, and the commit messages. Do not use the em dash or the en dash.

## Layout

The dependencies go in one direction: `host` and `dnf` <- `server` <- `cmd`.

- `host/`: Reads the machine identity (`/etc/machine-id`, hostname) and
  `/etc/os-release`.
- `dnf/`: Runs `dnf` and reads its output: `History()` (`history list`),
  `Info(entry)` (`history info`), NEVRA, dates, `NeedsRestarting()`, and
  `UpdateAvailableFrom()`. It runs `dnf` with `LC_ALL=C`, because the parser
  finds the fields by their English labels. Run `dnf` only through this package.
- `server/`: The client for the Txlog Server API. It contains the
  authentication (the API key has priority over basic authentication), the
  status checks, the server version (one request for each command), and the
  JSON that the agent sends.
- `cmd/`: The Cobra commands and the terminal output only. Only `initConfig()`
  in `cmd/root.go` reads configuration keys. It creates the `api` client.

## Conventions

- If a feature is necessary for a minimum server version, add a `MinVersion*`
  constant in `server/server.go`. Then use `api.RequireVersion(...)` before the
  feature. API keys are available on server 1.14.0 or later. `initConfig()`
  checks this when the command starts.
- Transaction IDs are `int` from the parser to `exec.Command`. Thus, no free
  text goes into a command line.
- Tests for parsers use real command output (`dnf/dnf_test.go`). Tests for the
  server client use `httptest` (`server/server_test.go`). These tests also check
  the JSON that the agent sends.
- Markdown files must pass markdownlint. Follow `.editorconfig`.
- The man page source is `man/txlog.1.md`. Pandoc renders it without the
  `smart` extension, so `--flag` does not change to a dash.
