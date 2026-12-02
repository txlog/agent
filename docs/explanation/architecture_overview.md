# Architecture Overview

This document gives the high-level architecture of the Txlog Agent. It also
shows how the agent connects to the other parts of the Txlog system.

## System Context

The Txlog Agent connects the local package manager (DNF) to the central Txlog
Server.

* **Local system**: The source of the data. The agent reads the DNF history
    with the `dnf history` commands.
* **Txlog Agent**: The agent reads the local data, puts it in a standard
    structure, and sends it to the server.
* **Txlog Server**: The destination. It keeps the transaction logs for
    analysis, audits, and reports.

## Data Flow

1. **Extraction**: The agent runs `dnf history list` and `dnf history info` to
    get the transaction data.
2. **Parsing**: Regular expressions change the text output into Go structures
    (`dnf.Entry`, `dnf.Transaction`, and `dnf.Package`).
3. **Synchronization**:
    * The agent gets from the server the IDs of the transactions that it has
        for this machine.
    * The agent compares the local IDs with the server IDs to find the missing
        transactions.
4. **Transmission**: The agent sends the missing transactions one at a time to
    the REST API (`POST /v1/transactions`).
5. **Report**: The agent sends an execution report (`POST /v1/executions`).
6. **Verification**: The `verify` command compares the local transactions and
    their packages with the data on the server.

## Code Structure

The code has four Go packages. Each package depends only on the packages
before it in this list:

1. **`host`** and **`dnf`**: Read the local system. `host` reads the machine
    identity and `/etc/os-release`. `dnf` runs `dnf` and reads its output.
2. **`server`**: The client for the Txlog Server API.
3. **`cmd`**: The commands and the terminal output.

## Design Principles

* **Idempotency**: You can run the agent many times. The agent does not create
    duplicate data, because it gets the server state before it sends data.
* **No local state**: The agent does not keep a local record of the data that
    it sent. The server is the only record of the data that it has.
* **No data loss**: If the agent cannot send a transaction, it stops and shows
    the error. The data stays in the local DNF history, and the next build sends
    it.
