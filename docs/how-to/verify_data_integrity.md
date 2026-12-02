# How to Verify Data Integrity

This guide shows how to compare the transaction history on your local machine
with the data on the Txlog Server.

## Run a Verification

Run this command:

```bash
sudo txlog verify
```

The command compares two things:

* The transaction IDs in the local DNF history and on the server.
* The packages of each transaction that the server has: action, name, epoch,
    version, release, architecture, and repository.

At the end, the command shows a summary and exits. The exit code is `0` if the
data is correct, and `1` if there is a problem.

## Interpret the Results

### Case 1: The Data Is Correct

The output shows:

```text
✓ Data integrity verified successfully!
All local transactions and items are properly replicated on the server.
```

No more steps are necessary.

### Case 2: Missing Transactions

The output shows a line for each transaction that the server does not have:

```text
  ✗ Transaction #100 exists locally but not on server
```

**Action**: Run a build to send the missing transactions:

```bash
sudo txlog build
```

### Case 3: Missing or Extra Packages

The output shows the packages that are different between the local history and
the server:

```text
  ✗ Transaction #49 is missing 34 package(s) on server
  ⚠ Transaction #49 has 34 extra package(s) on server
```

If the two counts are equal in each transaction, the server has the same
packages, but they have a different description. An agent upgrade that changed
how the agent reads package names causes this result.

**Action**: Replace the data on the server:

```bash
sudo txlog build --force
```

A usual `txlog build` does not correct this problem. The server already has
these transactions, so the build does not send them again. With `--force`, the
build sends all transactions, and the server replaces their packages.

Txlog Server 1.38.0 or later is necessary for `--force`. An older server cannot
replace transactions. With an older server, the agent shows a warning, ignores
`--force`, and sends only the missing transactions.

### Case 4: Transactions That the Agent Cannot Verify

The output shows an error for each transaction that the agent cannot read:

```text
  ✗ Could not get local details for transaction #12: exit status 1
  ✗ Could not get server details for transaction #12: ...
```

The summary shows the number of these transactions in the `Could not verify`
line.

**Action**:

1. Read the error for each transaction.
2. Correct the cause (for example, a network problem or a server problem).
3. Run `sudo txlog verify` again.

### Case 5: Differences That an Upgrade Does Not Explain

Sometimes the differences do not come from an agent upgrade. For example, the
same package has a different version on each side. In this condition, the local
history possibly has unauthorized changes.

1. Examine the local logs.
2. If you think that there is a security problem, speak to your system
    administrator.
