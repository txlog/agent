# How to Configure Authentication

This guide shows how to configure the Txlog Agent for a Txlog Server that uses
authentication. The agent supports two methods:

* **API key**: Recommended. Txlog Server 1.14.0 or later is necessary.
* **Basic authentication**: A username and a password.

If you set an API key and a username, the agent uses the API key only.

## Configure API Key Authentication

1. Open the configuration file:

    ```bash
    sudo nano /etc/txlog.yaml
    ```

2. Find the `server` section.

3. Remove the `#` from the `api_key` line. Then set your key:

    ```yaml
    server:
      url: https://your-server.com
      api_key: your_secret_api_key_here
    ```

4. Save the file.

When you set an API key, each command first gets the server version. If the
server is older than 1.14.0, the command stops with this error:

```text
API key compatibility error: server version 1.10.0 is older than 1.14.0
Upgrade the server or use basic authentication instead.
```

## Configure Basic Authentication

1. Open the configuration file:

    ```bash
    sudo nano /etc/txlog.yaml
    ```

2. Find the `server` section.

3. Remove the `#` from the `username` and `password` lines. Then set your
    credentials:

    ```yaml
    server:
      url: https://your-server.com
      username: your_username
      password: your_secure_password
    ```

4. Save the file.

The agent sends the credentials with each request. Use an HTTPS URL to protect
them.

## Do a Check of the Configuration

1. Run a build:

    ```bash
    sudo txlog build
    ```

2. If the server rejects the credentials, the agent stops with an error. The
    error is one of these:

    * An incorrect key, username, or password gives this error:

        ```text
        authentication failed: invalid credentials (API key or username/password)
        ```

    * Correct credentials without access to the server give this error:

        ```text
        server returned status code 403: ...
        ```
