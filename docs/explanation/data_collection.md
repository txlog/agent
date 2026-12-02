# Data Collection Explanation

This document gives the data that the Txlog Agent collects, and the reasons.

## Collected Data

### System Identification

- **Machine ID**: The agent reads it from `/etc/machine-id`. This identifier
  does not change when the hostname changes. Thus, the server can identify the
  same machine over time.
- **Hostname**: The hostname that the kernel reports. It gives a name that
  people can read.

### Package Data

- **Transaction history**: All DNF transactions. For each transaction:
  - The transaction ID, the start time, and the end time.
  - The user that started the transaction, and the return code.
  - The command line and the comment.
  - The actions and the number of changed packages.
  - The packages: action, name, epoch, version, release, architecture,
    repository, and the repository that the package came from.
  - The scriptlet output (the messages from the package scripts).

### System State

The agent sends these items in the execution report of each `txlog build`:

- **Operating system**: The `PRETTY_NAME` value from `/etc/os-release`.
- **Restart status**: This tells if the system must restart after updates. The
  agent gets it from `dnf needs-restarting -r`. Txlog Server 1.8.0 or later is
  necessary. If the command does not give a clear answer, the agent shows a
  warning and does not send the restart status.
- **Agent version**: The server uses it to monitor compatibility.

## Why the Agent Collects the Data

The Txlog system helps with these tasks:

- **Compliance audits**: Find who made changes, and when.
- **Security monitoring**: Find old or vulnerable packages on all servers.
- **Change management**: Know the history of changes on each system.
- **Troubleshooting**: Find the package changes that occurred before a
  problem.

## Privacy

Some regulations can consider the collected data as personally identifiable
information (PII):

- A machine ID identifies one system.
- Hostnames often contain information about the organization.
- Command lines can show application names or configurations.
- Usernames identify the persons that made changes.

Before you install the Txlog Agent, examine your data protection obligations.
