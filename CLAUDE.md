# Txlog Agent

Go CLI for RHEL-family hosts. It reads the DNF/YUM transaction history and sends
it to a Txlog server.

Main flow, `txlog build`: fetch the IDs the server has, parse the local history,
send what is missing (or everything with `--force`), then report the execution.

## Commands

```bash
make build    # bin/txlog (static, CGO off; version from .version via ldflags)
make fmt      # go fmt ./...
make vet      # go vet ./...
go test ./...
make man      # man/txlog.1.md -> man/txlog.1.gz (needs pandoc)
make rpm      # needs nfpm
go run main.go build --config /path/to/txlog.yaml
```

`.version` is the single source of the version.

## Layout

Dependencies point one way: `host` <- `dnf` <- `server` <- `cmd`.

- `host/`: machine identity (`/etc/machine-id`, hostname) and `/etc/os-release`.
- `dnf/`: everything read from the package manager: `History()`
  (`history list`), `Info(entry)` (`history info`), NEVRA splitting, dates,
  `NeedsRestarting()`. It picks `yum` or `dnf` from the OS version and runs it
  with `LC_ALL=C`, because the output is parsed by its English labels. Run the
  package manager only through this package.
- `server/`: the Txlog server API client: auth (API key preferred over basic
  auth), status checks, the server version (fetched once), the JSON sent.
- `cmd/`: Cobra commands and terminal output only. `initConfig()` in
  `cmd/root.go` is the only place that reads config keys; it builds `api`.

## Conventions

- A feature that needs a newer server gets a `MinVersion*` constant in
  `server/server.go` and is gated with `api.RequireVersion(...)`. API keys need
  server 1.14.0 or later, checked at startup in `initConfig()`.
- Transaction IDs stay `int` from parsing to `exec.Command`, so no free text
  reaches the command line.
- `cmd/version.go` runs `dnf check-update` directly, on purpose: it pairs with
  the `sudo dnf update txlog` hint printed next to it.
- Parsers are tested on real command output (`dnf/dnf_test.go`); the server
  client against `httptest` (`server/server_test.go`), including the JSON
  contract.
- Markdown must pass markdownlint; follow `.editorconfig`.
