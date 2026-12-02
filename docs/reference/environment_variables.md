<!-- markdownlint-disable MD033 MD013 -->
# Environment Variables Reference

This document gives the environment variables that change the behavior of the
Txlog Agent.

| Variable | Description | Values |
| :--- | :--- | :--- |
| `NO_COLOR` | Disables colors in the output. | Any value that is not empty<br>(for example, `1` or `true`). |
| `TERM` | If the value is `dumb`, the agent disables colors. | `dumb` |

The agent also disables colors if the output does not go to a terminal (for
example, to a file or to a pipe).

The agent always runs `dnf` with `LC_ALL=C`. Your locale variables do not change
how the agent reads the DNF output.

## Usage Example

```bash
# Run a build without colors
sudo NO_COLOR=1 txlog build
```
