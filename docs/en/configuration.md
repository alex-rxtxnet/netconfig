# Configuration

Most runtime settings are managed by an administrator in the Web UI. Changes are versioned and audited. Device secrets are never returned by the API after saving.

## Inventory sources

Open **Sources** and configure CSV, PostgreSQL or NetBox. Preview the source before synchronization. Each source owns only its own records; a failed or incomplete synchronization does not replace valid inventory.

CSV paths refer to the NetConfig server or container, not the administrator's computer. SQL sources accept one read-only `SELECT` or `WITH` query. NetBox uses paginated device reads and a read-only token. Use HTTPS outside isolated laboratories.

For each source, configure field mapping, an optional daily schedule and the policy for missing devices. Disabling polling preserves configuration history.

## Credentials and assignment rules

Create a credential group with the device username and password. If privileged mode is required, create an ordered enable-password group. Then create an assignment rule that matches source, vendor and model and selects:

- a polling profile;
- a credential group;
- an ordered list of SSH, Telnet or SSH-via-jump-host methods and ports;
- a rule priority. Lower values run first, and the first matching rule wins.

Enable polling for new and returning devices in the source policy, then synchronize. Inventory remains read-only; assignments are changed through rules.

## Polling execution

Under **Settings**, configure concurrent devices, connection timeout, total run timeout and retry attempts. The global daily schedule polls active devices but does not synchronize sources. Source schedules are configured separately.

A device cannot have overlapping polls. Long command lists can be split into several sessions by the profile.

## Storage and remote Git

The SQLite database stores inventory, users, settings and run statistics. The Git directory stores raw and processed snapshots with version history. Existing files are not moved automatically when paths change; a restart is required.

Optional remote Git pushes occur after new local commits. A remote failure does not discard the local snapshot. Configure repository URL, branch and encrypted SSH or HTTP credentials.

## Interface language

English, Russian, German, Spanish and Simplified Chinese are available under **Settings**. The selected language applies to all users. See [Security](security.md) and [Polling profiles](profiles.md).
