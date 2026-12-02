# How to Secure the Configuration

This guide shows how to protect the credentials in the `/etc/txlog.yaml` file.

## Set the File Permissions

The configuration file contains secrets (an API key or a password). Only the
root user must read it.

The RPM package installs the file with the correct permissions. Use this
procedure if you copied or edited the file in a different way.

1. Set the owner of the file to root:

    ```bash
    sudo chown root:root /etc/txlog.yaml
    ```

2. Set the permissions to `600` (read and write for the owner only):

    ```bash
    sudo chmod 600 /etc/txlog.yaml
    ```

## Do a Check of the Permissions

1. Show the permissions:

    ```bash
    ls -l /etc/txlog.yaml
    ```

2. Compare the output with this example:

    ```text
    -rw------- 1 root root ... /etc/txlog.yaml
    ```

3. If the output shows `-rw-r--r--` or different permissions, do the
    `chmod` step again.

## Use HTTPS

The agent sends the API key or the password with each request. Make sure that
`server.url` starts with `https://`.
