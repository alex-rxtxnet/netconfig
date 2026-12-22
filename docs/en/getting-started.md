# Getting started

This sequence takes you from an empty NetConfig installation to the first configuration snapshot. The example uses a laboratory MikroTik RouterOS device and a CSV inventory. Web UI labels remain in English because the screenshots show the English interface.

Complete [Installation](installation.md) first. Use an administrator account and an isolated test device rather than production equipment.

## Setup sequence

1. [First sign-in and password change](getting-started/access.md) — sign in and change the initial administrator password.
2. [Device credentials](getting-started/device-profile.md) — create a group containing the device username and password.
3. [Polling profiles](getting-started/profiles.md) — define commands, CLI prompts and other device connection parameters.
4. [Inventory source and assignment rule](getting-started/inventory.md) — import a device from CSV and associate it with a profile and credentials.
5. [Polling and change history](getting-started/polling.md) — run the first poll, check an unchanged result, a diff and run details.

Follow the pages in order: each one uses objects created earlier. When finished, continue with the [Interface reference](interface.md), [Configuration](configuration.md) and [Security](security.md).
