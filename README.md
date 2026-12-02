# Transaction Log Agent

<!-- markdownlint-disable MD033 -->
<p align="center">
  <p align="center">
    <img width="100" height="100" src="https://raw.githubusercontent.com/txlog/.github/refs/heads/main/profile/logbook.png" alt="The Logo">
  </p>
  <p align="center">
    <strong>Track RPM transactions on your datacenter</strong>
  </p>
  <p align="center">
    <a href="https://semver.org">
      <img src="https://img.shields.io/badge/SemVer-2.0.0-22bfda.svg" alt="SemVer Format">
    </a>
    <a href="https://github.com/txlog/.github/blob/main/profile/CODE_OF_CONDUCT.md">
      <img src="https://img.shields.io/badge/Contributor%20Covenant-2.1-4baaaa.svg" alt="Contributor Covenant">
    </a>
    <a href="https://newreleases.io/github/txlog/agent">
      <img src="https://newreleases.io/badge.svg" alt="NewReleases">
    </a>
    <a href="https://deepwiki.com/txlog/agent">
      <img src="https://deepwiki.com/badge.svg" alt="Ask DeepWiki">
    </a>
  </p>
</p>

This repository contains the Txlog Agent. The agent reads the DNF transaction
history of an RPM-based system and sends it to a central Txlog Server. The server
uses the data for monitoring and analytics. System administrators can then see
the package changes on all their systems.

The agent operates on RHEL 8 or later, and on compatible distributions.

## Installation

```bash
sudo dnf localinstall -y https://rpm.rda.run/repo.rpm
sudo dnf install -y txlog
```

## Configuration

Set the address of your [Txlog Server](https://txlog.rda.run/docs/server) in the
`/etc/txlog.yaml` file:

```yaml
server:
  url: https://txlog-server.example.com:8080
  # If your server uses API key authentication,
  # remove the "#" and set the API key
  # api_key: txlog_your_api_key_here
  # If your server uses basic authentication,
  # remove the "#" and set the username and the password
  # username: bob_tables
  # password: correct-horse-battery-staple
```

> [!IMPORTANT]
> **API key compatibility:** API key authentication is available on Txlog Server
> 1.14.0 or later. If you set an API key, each command first gets the server
> version. If the server is older than 1.14.0, the command stops with an error.
> In this condition, upgrade the server or use basic authentication.

## Security

The `/etc/txlog.yaml` file contains the server URL and the credentials (an API
key, or a username and a password). Only the root user must read this file.

The RPM package installs the file with permissions `600`. If you copied or
edited the file in a different way, set the permissions again:

```bash
sudo chmod 600 /etc/txlog.yaml
```

## Data Collection and Privacy

The agent collects this data:

- **Machine ID**: The unique identifier in `/etc/machine-id`. It does not
  change when the system restarts.
- **Hostname**: The system hostname that the kernel reports.
- **Transaction data**: The DNF history. This includes the command lines, the
  users, the times, and the changed packages (name, epoch, version, release,
  architecture, and repository).
- **System information**: The operating system name from `/etc/os-release`, and
  if the system must restart after updates.

### Data Transmission

The agent sends all data to the Txlog Server that you configure. Make sure that
you:

- Use HTTPS to encrypt the data.
- Protect your API keys and credentials.
- Set data retention policies on your server.

### Compliance

Some jurisdictions have data protection regulations (for example, GDPR or CCPA).
In these jurisdictions, make sure that your use of the agent obeys the local
laws.

## Usage

All commands read `/etc/txlog.yaml`. Only the root user can read this file, so
use `sudo`.

To send the transactions to the server:

```bash
sudo txlog build
```

To compare the local DNF history with the data on the server:

```bash
sudo txlog verify
```

The `verify` command finds:

- Transactions that are in the local history but not on the server.
- Transactions that have different packages on the server.
- Transactions that the agent cannot verify.

If the server does not have some transactions, run `sudo txlog build`.

If the server has a transaction with different packages, run
`sudo txlog build --force`. A usual build does not send a transaction that the
server already has. With `--force`, the agent sends all transactions, and the
server replaces them. Txlog Server 1.38.0 or later is necessary for `--force`.

To show the agent version and the server version:

```bash
sudo txlog version
```

## Environment Variables

### NO_COLOR

All `txlog` commands obey the `NO_COLOR` environment variable, as
[no-color.org](https://no-color.org) defines it. If `NO_COLOR` has a value that
is not empty, the agent does not show colors. The symbols in the output (for
example `✓` and `⚠`) stay.

```bash
sudo NO_COLOR=1 txlog build
```

Put the variable after `sudo`, because `sudo` removes the variables of the user.

The agent also does not show colors if the output does not go to a terminal
(for example, in a CI/CD pipeline or a log file).

## 🪴 Project Activity

![Alt](https://repobeats.axiom.co/api/embed/298f7dad0c28ebbcc34d7906ca99ec3c92fd3755.svg "Repobeats analytics image")

## Development

To change this project, install these tools.

### Go

```bash
wget https://go.dev/dl/go1.27.4.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.27.4.linux-amd64.tar.gz
echo "export PATH=$PATH:/usr/local/go/bin" >> ~/.bashrc
source ~/.bashrc
rm go1.27.4.linux-amd64.tar.gz
```

### nFPM

The GoReleaser repository contains nFPM.

```bash
echo '[goreleaser]
name=GoReleaser
baseurl=https://repo.goreleaser.com/yum/
enabled=1
gpgcheck=0' | sudo tee /etc/yum.repos.d/goreleaser.repo
sudo dnf install -y nfpm
```

### Pandoc

```bash
wget https://github.com/jgm/pandoc/releases/download/3.10.2/pandoc-3.10.2-linux-amd64.tar.gz
tar zxvf pandoc-3.10.2-linux-amd64.tar.gz
sudo mv pandoc-3.10.2/bin/pandoc /usr/bin/pandoc
rm -rf pandoc-*
```

### Development Commands

The `Makefile` contains the development commands. Run `make` to show all
options.

- `make clean`: Remove the compiled binaries and packages.
- `make build`: Build a production binary in the `./bin` directory.
- `make man`: Compile the `txlog` manual page.
- `make rpm`: Create an `.rpm` package.

## Contributing

1. Fork the repository (<https://github.com/txlog/agent/fork>).
2. Create a feature branch (`git checkout -b my-new-feature`).
3. Commit your changes (`git commit -am 'Add some feature'`).
4. Push the branch (`git push origin my-new-feature`).
5. Create a pull request.

## License

[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2Ftxlog%2Fagent.svg?type=large)](https://app.fossa.com/projects/git%2Bgithub.com%2Ftxlog%2Fagent?ref=badge_large)
