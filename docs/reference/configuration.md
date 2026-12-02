<!-- markdownlint-disable MD033 MD013 -->
# Configuration File Reference

This document gives the configuration parameters of the Txlog Agent.

**File Location:** `/etc/txlog.yaml` (you can change it with `--config`)
**Format:** YAML

## Server Configuration (`server`)

Parameters for the connection to the Txlog Server.

| Parameter | Type | Required | Description |
| :--- | :--- | :--- | :--- |
| `server.url` | string | **Yes** | The base URL of the Txlog Server<br>(for example, `https://txlog.example.com`). |
| `server.api_key` | string | No | The API key for authentication.<br>Txlog Server 1.14.0 or later is necessary. Each command checks the server version first. |
| `server.username` | string | No | The username for basic authentication. |
| `server.password` | string | No | The password for basic authentication. |

If you set `server.api_key` and `server.username`, the agent uses the API key
only.

## Agent Configuration (`agent`)

Parameters for the behavior of the agent.

| Parameter | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `agent.check_version` | boolean | `true` | If `true`, `txlog version` looks for a newer agent version<br>at `https://txlog.rda.run/agent/version`. The other commands do not look. |

## Example Configuration

```yaml
server:
  url: https://txlog.internal:8080
  # Authentication (use one method)
  # Method 1: API key (recommended)
  api_key: "txlog_prod_..."
  # Method 2: Basic authentication
  # username: "admin"
  # password: "secure_password"

agent:
  check_version: true
```
