# Getting Started with Txlog Agent

This tutorial shows how to install, configure, and run the Txlog Agent for the
first time. At the end, the agent sends the RPM transaction history of your
system to a central Txlog Server.

## Prerequisites

Before you start, make sure that you have:

1. **A Linux system that uses DNF**: RHEL 8 or later, or a compatible
   distribution (for example, Fedora, CentOS Stream, AlmaLinux, Rocky Linux).
2. **Root or sudo access** to the system.
3. **A Txlog Server** that operates, and its URL.
    * If you do not have a server, ask your team lead for the URL.

## Step 1: Install the Agent

1. Add the Txlog repository:

    ```bash
    sudo dnf localinstall -y https://rpm.rda.run/repo.rpm
    ```

2. Install the agent:

    ```bash
    sudo dnf install -y txlog
    ```

3. Show the agent version:

    ```bash
    sudo txlog version
    ```

    The output is similar to this:

    ```text
    ============================================================
    📦 Txlog Agent:  v26.12.0
    🖥️ Txlog Server: unknown
    ============================================================
    ```

    The server version is `unknown` because the agent does not have the server
    URL yet.

The configuration file contains credentials. Only the root user can read it.
Thus, you must use `sudo` for all `txlog` commands.

## Step 2: Configure the Agent

The configuration file is `/etc/txlog.yaml`.

1. Open the file in a text editor:

    ```bash
    sudo nano /etc/txlog.yaml
    ```

2. Find the `server` section:

    ```yaml
    server:
      url: https://localhost:8080
      # api_key: txlog_your_api_key_here
    ```

3. Set `url` to the URL of your Txlog Server.

4. If your server uses authentication, remove the `#` from the `api_key` line.
    Then set your API key. Alternatively, set `username` and `password`.

    Example with an API key:

    ```yaml
    server:
      url: https://my-txlog.internal:443
      api_key: txlog_prod_123456
    ```

5. Save the file.

## Step 3: Send Your Transactions

1. Run the `build` command:

    ```bash
    sudo txlog build
    ```

    The agent reads the local DNF history. Then it sends to the server each
    transaction that the server does not have.

2. Read the summary at the end of the output. A successful build shows one of
    these lines:

    ```text
    ✓ Build completed successfully!
    ℹ Build completed - all transactions already synced
    ```

## Step 4: Verify the Data

1. Run the `verify` command:

    ```bash
    sudo txlog verify
    ```

    The agent compares the local history with the data on the server.

2. Read the result:

    * **`✓ Data integrity verified successfully!`**: The data is correct. No
        more steps are necessary.
    * **A transaction "exists locally but not on server"**: Run
        `sudo txlog build` again.
    * **A transaction has missing and extra packages**: The server has the
        transaction, but an older agent recorded it differently. Run
        `sudo txlog build --force` to replace it.

For more information, see
[How to Verify Data Integrity](../how-to/verify_data_integrity.md).

## Next Steps

* Read the **How-to Guides** to configure authentication or to run the agent in
    CI/CD.
* Read the **Explanation** section to learn how the agent keeps the data
    correct.
