<!-- markdownlint-disable MD033 MD013 -->
# CLI Command Reference

This document is a technical reference for the `txlog` command-line interface.

## Global Flags

These flags apply to all commands:

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `--config` | string | `/etc/txlog.yaml` | The path to the configuration file. |
| `--help` | bool | `false` | Shows the help for the command. |

## Start of Each Command

Before each command, the agent reads the configuration file. The command stops
with exit code `1` if:

* The agent cannot read the configuration file.
* The configuration file does not set `server.url`.
* The configuration file sets `server.api_key`, and the server version is older
    than 1.14.0 or the agent cannot get it.

## Commands

### `txlog build`

Reads the local DNF history and sends the transactions to the Txlog Server.

**Usage:**

```bash
txlog build [flags]
```

**Flags:**

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `--force` | bool | `false` | Sends all transactions, and the server replaces the transactions that it has.<br>Txlog Server 1.38.0 or later is necessary. |

By default, the agent gets from the server the IDs of the transactions that it
has. Then the agent sends only the other transactions. With `--force`, the agent
sends all transactions, and the server replaces the stored transactions and
their packages. Use `--force` after an agent upgrade that changed how the agent
reads transaction data.

With a server older than 1.38.0, the agent shows a warning and ignores
`--force`.

At the end, the agent sends an execution report to the server. The report
contains the result, the transaction counts, the agent version, and the
operating system name. With Txlog Server 1.8.0 or later, the report also tells
if the host must restart.

**Exit Codes:**

| Code | Description |
| :--- | :--- |
| `0` | Success. The agent sent all missing transactions, or the server already had them. |
| `1` | Error. The agent could not read the local history, or could not get data from the server or send data to it.<br>The execution report contains the counts of the transactions before the error. |

### `txlog verify`

Compares the local DNF history with the data on the server. The command finds
missing transactions and packages that are different.

**Usage:**

```bash
txlog verify [flags]
```

**Exit Codes:**

| Code | Description |
| :--- | :--- |
| `0` | Success. The server has all local transactions, with the same packages. |
| `1` | Failure. There are missing transactions, missing packages, or extra packages.<br>Or, the agent could not verify one or more transactions. Or, the command could not run. |

### `txlog version`

Shows the version of the Txlog Agent and of the Txlog Server.

If `agent.check_version` is `true`, the command also looks for a newer agent
version. If a newer version is available, the command shows how to update.

**Usage:**

```bash
txlog version [flags]
```

**Exit Codes:**

| Code | Description |
| :--- | :--- |
| `0` | Success. If the agent cannot get the server version, it shows `unknown`. |
| `1` | The command could not start. See [Start of Each Command](#start-of-each-command). |
