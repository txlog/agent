# Design Choices and Patterns

This document gives the technical choices and the design patterns in the code.

## CLI Framework: Cobra and Viper

The agent uses **Cobra** for the command structure and **Viper** for the
configuration file.

* **Why**: Many Go projects use these libraries (for example, Kubernetes, Hugo,
    and GitHub CLI). They give a standard way to read flags and configuration
    files.
* **Pattern**: The `cmd/` package contains the commands. The `main.go` file is
    very small. Only the `cmd` package reads configuration keys.

## HTTP Client: Resty

The agent uses **Resty** for HTTP requests to the server.

* **Why**: Resty encodes and decodes JSON and sets the headers on each request.
    Thus, the agent has less code than with the standard `net/http` library.
* **Pattern**: The `server` package contains all requests to the server. It
    gets the server version one time for each command.

## Parsing Strategy: Regular Expressions

The agent reads the `dnf` output with regular expressions.

* **Why not `libdnf`**: A connection to `libdnf` uses C bindings (cgo). This
    makes the build and cross-compilation more difficult. When the agent reads
    the CLI output, it can be a static Go binary. This binary operates on
    different RPM-based distributions, without more dependencies.
* **Trade-off**: A change to the DNF output format can stop the parser. Tests
    with real DNF output find these problems.
* **Locale**: The agent finds the fields by their English labels (for example,
    `Begin time`). Thus, the agent runs `dnf` with `LC_ALL=C`, so that a
    different system language does not change the labels.

## Server Compatibility

Some features are necessary for a minimum server version. The `server` package
has a constant for each of these versions. The agent compares the server version
with the constant before it uses the feature.

| Feature | Minimum server version |
| :--- | :--- |
| Restart status in the execution report | 1.8.0 |
| API key authentication | 1.14.0 |
| Replacement of stored transactions (`--force`) | 1.38.0 |

## Error Handling

The agent uses the standard Go error pattern and adds context to each error.

* **Pattern**: Each function returns its errors to the caller. The `Run`
    function of the Cobra command shows the error and stops the command.
* **User feedback**: The agent shows errors in red with a `✗` symbol, and
    warnings in yellow with a `⚠` symbol. A warning does not stop the command.
