# Data Synchronization Process

This document gives the logic that the `txlog build` command uses to
synchronize data with the server.

## The "Build" Concept

Some monitoring agents get system events in real time. The Txlog Agent does not.
It reads the history and sends the data in batches. This model has two
advantages:

1. **Reliability**: The agent also sends the transactions that occurred when it
    did not run.
2. **Simplicity**: The agent does not need kernel hooks or a background
    service.

## Synchronization Logic

### 1. Host Identification

The agent identifies the machine with:

* **Machine ID**: From `/etc/machine-id`. This is the primary unique key.
* **Hostname**: A name that people can read.

### 2. State Comparison

Before the agent sends data, it compares the local state with the server state:

```go
// Simplified logic
local_transactions = dnf_history()
server_transactions = api.saved_transaction_ids(machine_id, hostname)

missing_transactions = local_transactions - server_transactions
```

Thus:

* The agent does not send again the data that the server already has.
* If the agent did not run for a long time, the next build sends all the
    transactions that occurred in that time.

### 3. Replacement of Stored Transactions

The comparison uses only the transaction IDs. It does not compare the data in
the transactions. Thus, it cannot find a transaction that the server has with
incorrect data. For example, an agent upgrade can change how the agent reads
the DNF output. After the upgrade, the IDs are the same, but the stored package
data is different from the data that the new agent sends.

For this condition, use `txlog build --force`. With `--force`, the agent does
not compare the IDs and sends all transactions. The server replaces each stored
transaction. You do not have to delete the host from the server.

Each request that sends a transaction asks the server to replace a stored copy.
Without `--force`, this replaces only a transaction that is not in the ID list,
but that the server has as an incomplete copy.

Txlog Server 1.38.0 or later is necessary for the replacement. With an older
server, the agent shows a warning, ignores `--force`, and sends only the
missing transactions.

### 4. One Request for Each Transaction

The agent sends each missing transaction in a separate request. Each request
contains a full transaction:

* The metadata (ID, user, time, command line).
* A list of all changed packages (install, upgrade, removal).
* The scriptlet output (the messages from the RPM scripts).

Thus, the server always has the full data of each transaction that it stores.

### 5. Execution Report

At the end of the build, the agent sends an execution report. If the build
failed, the report contains the error and the transaction counts before the
error.
