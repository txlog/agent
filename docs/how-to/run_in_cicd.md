# How to Run in CI/CD Pipelines

This guide shows how to run the Txlog Agent in automated environments, for
example CI/CD pipelines and scripts.

## Colors in the Output

The agent shows colors in a terminal. The agent does not show colors if the
output goes to a file or to a pipe. Most CI/CD systems collect the output that
way. Thus, the agent usually does not show colors in CI/CD logs.

The symbols in the output (for example `✓`, `⚠`, and `🔍`) are not colors. The
agent always shows them.

## Disable Colors

To disable colors in all conditions, set the `NO_COLOR` environment variable.

### Option 1: Set the Variable for One Command

```bash
sudo NO_COLOR=1 txlog build
```

Put the variable after `sudo`. By default, `sudo` removes the variables of the
user from the environment.

### Option 2: Set the Variable for a Root Shell Script

```bash
export NO_COLOR=1

txlog build
txlog verify
```

## Use the Exit Code

Each command exits with code `0` when it is successful, and with code `1` when
it fails. Use the exit code to stop a pipeline. For example, `txlog verify`
exits with code `1` if the data on the server is not correct.

## Example: GitHub Actions Workflow

```yaml
- name: Sync RPM History
  run: |
    sudo NO_COLOR=1 txlog build
    sudo NO_COLOR=1 txlog verify
```
