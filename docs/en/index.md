# NetConfig documentation

NetConfig collects network device configurations over SSH and Telnet, stores polling results and statuses, and keeps configuration history in Git.

## Start here

- [Installation](installation.md) — run NetConfig with Docker Compose and create the first administrator.
- [Configuration](configuration.md) — inventory sources, credentials, connection rules, polling and storage.
- [Security](security.md) — master key modes, encrypted secrets, users and TLS.
- [Backup and restore](backup-restore.md) — SQLite and Git archives and their consistency checks.
- [Polling profiles](profiles.md) — commands, batched sessions, prompts, replacements and output parsing.
- [Development](development.md) — build, test and contribute.

## Understand polling results

**Data received** means that the current collection completed, even when the configuration is unchanged. **Data received, changes detected** additionally means that a new Git version was saved. **Not all data received** means that some commands failed. **Could not retrieve data** means that no usable result was obtained. Open the device run for command results, connection attempts and the actual error category.

## Documentation languages

[English](index.md) · [Русский](../ru/index.md) · [Deutsch](../de/index.md) · [Español](../es/index.md) · [简体中文](../zh-CN/index.md)
