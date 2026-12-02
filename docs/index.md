# Txlog Agent Documentation

The Txlog Agent reads the DNF transaction history of an RPM-based system. It
sends this data to a central Txlog Server, where you can monitor and analyze it.

## Documentation Structure

The documentation has four sections.

### 1. [Tutorials](tutorials/getting_started.md)

Lessons for new users.

* **[Getting Started](tutorials/getting_started.md)**: Install, configure, and
    run the agent for the first time.

### 2. [How-to Guides](how-to/)

Procedures for specific tasks.

* **[Configure Authentication](how-to/configure_authentication.md)**: Set an
    API key or a username and password.
* **[Verify Data Integrity](how-to/verify_data_integrity.md)**: Compare the
    local history with the data on the server.
* **[Run in CI/CD](how-to/run_in_cicd.md)**: Run the agent in automated
    pipelines.
* **[Secure Configuration](how-to/secure_configuration.md)**: Protect your
    credentials.

### 3. [Reference](reference/)

Technical descriptions.

* **[CLI Commands](reference/cli_commands.md)**: `build`, `verify`,
    `version`.
* **[Configuration](reference/configuration.md)**: The `txlog.yaml`
    parameters.
* **[Environment Variables](reference/environment_variables.md)**:
    `NO_COLOR` and `TERM`.

### 4. [Explanation](explanation/)

Background information.

* **[Architecture Overview](explanation/architecture_overview.md)**: How the
    system works.
* **[Data Collection](explanation/data_collection.md)**: The data that the
    agent collects, and why.
* **[Data Synchronization](explanation/data_synchronization.md)**: How the
    agent synchronizes data with the server.
* **[Design Choices](explanation/design_choices.md)**: Why the agent uses Go,
    Cobra, and regular expressions.

---

## Quick Links

* **Project Repository**: [github.com/txlog/agent](https://github.com/txlog/agent)
* **Issue Tracker**: [github.com/txlog/agent/issues](https://github.com/txlog/agent/issues)
