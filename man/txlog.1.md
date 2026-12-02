---
title: txlog
section: 1
header: Transaction Log - Agent
footer: txlog 0-dev
date: January 1, 1970
---

# NAME

**txlog**: Send the DNF transaction history of a system to a Txlog Server.

# SYNOPSIS

**txlog** [*COMMAND*] [*FLAGS*]

# DESCRIPTION

The **txlog** command reads the DNF transaction history of an RPM-based system.
It sends the transactions to a Txlog Server, where you can monitor and analyze
them. The data shows the package installations, upgrades, and removals on each
system over time.

The agent operates on RHEL 8 or later, and on compatible distributions.

The configuration file contains credentials, and only the root user can read
it. Thus, run all commands with **sudo**.

# COMMANDS

**build**
: Read the local DNF history and send the transactions that the server does not
have. At the end, send an execution report. See **--force** in FLAGS.

**verify**
: Compare the local DNF history with the data on the server. See DATA
INTEGRITY VERIFICATION.

**version**
: Show the agent version and the server version. If **check_version** is true,
also look for a newer agent version.

**help**
: Show the help for a command.

# FLAGS

**--config** *file*
: Use *file* as the configuration file. The default is /etc/txlog.yaml.

**--force**
: For **build** only. Send all transactions, and not only the transactions
that the server does not have. The server replaces the transactions that it
has. Use this flag to correct the data of a host that an older agent recorded.
You do not have to delete the host from the server. Txlog Server 1.38.0 or
later is necessary. With an older server, the agent shows a warning, ignores
the flag, and sends only the missing transactions.

**--help**
: Show the help. Use "txlog [command] --help" to show the help for a command.

# EXIT STATUS

**0**
: The command was successful.

**1**
: The command failed. Each command also exits with 1 if the agent cannot read
the configuration file, if **url** is not set, or if the API key check fails.
For **verify**, 1 also means that the data on the server is not correct.

# ENVIRONMENT VARIABLES

**NO_COLOR**
: If the value is not empty, the agent does not show colors. The symbols in
the output (for example ✓ and ⚠) stay. See <https://no-color.org>. Example:
`sudo NO_COLOR=1 txlog build`

**TERM**
: If the value is `dumb`, the agent does not show colors.

The agent also does not show colors if the output does not go to a terminal.
The agent always runs **dnf** with `LC_ALL=C`, so that the locale does not
change the DNF output.

# CONFIGURATION FILE

**/etc/txlog.yaml**
: The configuration file, in YAML format. To change an option, remove the `#`
from its line and set the value. The RPM package installs the file with
permissions 600, owner root.

# CONFIGURATION OPTIONS

## Agent section

**check_version** (boolean)
: If true, **txlog version** gets the latest agent version from
<https://txlog.rda.run/agent/version>. The other commands do not use this
option. Default: true

## Server section

**url** (string, necessary)
: The URL of the Txlog Server. Include the protocol (http or https). Include the
port if the server does not use the default port. If **url** is not set, all
commands stop with an error.

### Authentication

The agent supports two authentication methods: API key and basic
authentication. Configure only one method.

**api_key** (string, optional)
: The API key for the Txlog Server. This is the recommended method. The key has
the format `txlog_...`. The agent sends it in the `X-API-Key` HTTP header.
Default: not set

**username** (string, optional)
: The username for basic authentication. Set it together with **password**.
Default: not set

**password** (string, optional)
: The password for basic authentication. Set it together with **username**.
Default: not set

**Note:** If you set **api_key** and **username**, the agent uses the API key
and ignores the username and the password.

### API Key Server Compatibility

API key authentication is available on Txlog Server 1.14.0 or later. If you set
an API key, each command first gets the server version. If the server is older
than 1.14.0, the command stops with an error.

To correct this error, do one of these steps:

1. Upgrade the Txlog Server to version 1.14.0 or later.
2. Use basic authentication (**username** and **password**).

Error messages:

- **"authentication failed: invalid credentials (API key or
  username/password)"**: The server rejected the credentials. Make sure that
  the API key, or the username and the password, are correct and active on the
  server.
- **"server version X is older than 1.14.0"**: The server cannot use API keys.
  Upgrade the server to 1.14.0 or later.
- **"failed to connect to server"**: The agent cannot reach the server. Do a
  check of the URL and of the network connection.

# DATA INTEGRITY VERIFICATION

The **txlog verify** command compares the local DNF history with the data on
the Txlog Server.

The command does these checks:

1. **Missing transactions**: It finds the transactions that are in the local
   history, but not on the server. These transactions possibly did not go to
   the server because an earlier **txlog build** failed.

2. **Transaction packages**: For each transaction that the server has, it
   compares the packages. The comparison uses these fields:
   - The package name, epoch, version, release, and architecture.
   - The action (for example, Install, Upgrade, or Removed).
   - The repository.

The output uses these symbols:

- **✓ (green)**: The data is correct.
- **✗ (red)**: A problem: a missing transaction, missing packages, or a
  transaction that the agent cannot verify.
- **⚠ (yellow)**: A warning: the server has extra packages.

After **txlog verify**, the correction depends on the problem:

- **Missing on server**: Run **txlog build**. The server does not have these
  transactions, so a usual build sends them.
- **Missing or extra items**: Run **txlog build --force**. The server already
  has these transactions, so a usual build does not send them. Only a build
  with **--force** replaces their packages. An agent upgrade that changed how
  the agent reads package names causes this problem.
- **Could not verify**: The agent could not read the local or the server data
  of a transaction. Read the error for the transaction, correct the cause, and
  run **txlog verify** again.

Examples:

```bash
# Verify the data
sudo txlog verify

# Use a different configuration file
sudo txlog verify --config /path/to/custom/txlog.yaml
```

# EXECUTION REPORT

At the end of each **txlog build**, the agent sends an execution report to the
server. The report contains:

- The result, and the error if the build failed.
- The number of transactions that the agent processed and sent. If the build
  failed, these are the numbers before the error.
- The agent version.
- The operating system name (**PRETTY_NAME** from `/etc/os-release`).
- The restart status (see below).

## Restart Status

With Txlog Server 1.8.0 or later, the report also tells if the system must
restart. The agent gets this information from **dnf needs-restarting -r**. The
agent sends the result and the full output of the command. Administrators can
then find the systems that must restart after an update, for example a kernel
or systemd update.

The **dnf-plugins-core** package contains **needs-restarting**. The RPM package
of the agent installs it. If **needs-restarting** does not give a clear answer,
the agent shows a warning and does not send the restart status.

# BUGS

Submit bug reports at
<https://github.com/txlog/agent/issues>

# SEE ALSO

The full documentation and the source code are at
<https://txlog.rda.run>
