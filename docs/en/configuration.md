# Configuration

Operational settings are configured through the Web UI using an `admin` account. Device, inventory-source and external-authentication secrets are stored encrypted and are never returned to the browser. For an illustrated first-device setup, see [Getting started](getting-started.md).

The labels below match the English interface shown in the screenshots.

## Inventory sources

Open **Sources → Add source** and select one of the following types:

- **CSV file** — a delimited file on the server or inside the NetConfig container;
- **PostgreSQL**, **MySQL** or **SQLite** — inventory from a database;
- **NetBox** — devices retrieved through the NetBox API.

CSV and SQLite paths are relative to the NetConfig server, not the administrator's computer. The container must be able to read the file; add a read-only Docker Compose mount if necessary. SQL sources accept one read-only `SELECT` or `WITH` query. Use a separate database account with the minimum required privileges.

For NetBox, enter the base URL without an API path and a token with permission to read devices. NetBox field mapping is fixed: ID, name, primary IP, vendor and model. Use HTTPS outside an isolated laboratory; **Allow HTTP in the lab** sends the token without encryption.

On the **Field mapping** tab for CSV and SQL, map column names to **External ID**, **Device name**, **IP address**, **Vendor** and **Model**. The external ID must be stable and unique within the source.

![Inventory source field mapping](../images/source-device.png)

The **Schedule** tab configures:

- **Automatic synchronization**, plus the time and time zone of daily synchronization;
- **Enable new devices** and **Enable returning devices** — automatically enable polling for new and returning devices;
- **If a device disappears** — disable its polling or only mark it missing;
- **Source active** — temporarily exclude the source from synchronization without deleting its settings.

**Save** stores the source. **Preview** saves it, starts synchronization and opens the imported inventory. Each source manages only its own records. If synchronization fails or returns incomplete data, the active inventory is not replaced. Disabling polling preserves configuration history.

## Credentials

Under **Credentials → Login groups**, create a group with a permanent **Group ID**, a readable **Display name**, and the device username and password. The ID cannot be changed after creation. An empty password field during editing preserves the previous value.

![Device credential group form](../images/credentials.png)

If commands require privileged mode, open **Credentials → Enable passwords** and create an ordered password group. Passwords are tried from top to bottom until one succeeds. The enable-password group is selected in the polling profile, not in the assignment rule.

## Assignment rules

Open **Assignment rules → Add** and configure:

- **Scope**, **Vendor from source** and **Comma-separated models** — matching conditions;
- **Polling command profile** — commands and output processing;
- **Credential group** — connection credentials;
- **Connection methods** — an ordered list of SSH, Telnet or SSH via jump host methods and ports;
- **Priority** — lower values are evaluated first, and the first matching rule applies.

![Assignment rule and connection methods](../images/assignment-rule.png)

Connection methods are tried from top to bottom until one succeeds. For **SSH via jump host**, first create a server under **SSH jump host**. After changing a rule, synchronize the source again: existing assignments are not recalculated merely by saving the form.

Inventory is read-only. Device assignments are changed through rules and synchronization, not by editing a device row.

## Polling settings

Under **Settings → Execution**, configure:

- **Concurrent devices** — from 1 to 100 simultaneous devices;
- **Connection, seconds** — from 1 to 300 seconds per connection method;
- **Entire run, seconds** — from 30 to 3600 seconds for the whole run, including batched reconnections;
- **Retry attempts** — from 0 to 5 retries after a failed run; zero means one attempt.

One device cannot be polled by two runs simultaneously. A profile can split a long command list across several sessions.

**Settings → Global polling schedule** polls all active devices daily at the specified time and time zone. It does not synchronize sources: their schedules are configured separately under **Sources**. Manual polling remains available when the schedule is enabled.

![Execution settings, interface language and polling schedule](../images/settings-execution.png)

## Storage and remote Git

SQLite stores inventory, users, settings and run statistics. The Git directory stores raw and processed snapshots with version history.

Under **Settings → Storage**, you can change the SQLite and Git paths. Existing files are not moved automatically. After saving, choose **Restart and apply** and confirm the restart; active polls will be interrupted. The previous paths remain in use until the restart.

If **Push new snapshots to remote Git** is enabled, a push occurs after each new local commit. A remote push failure does not delete the local snapshot. Enter a URL without credentials, a branch and one authentication method: SSH private key, SSH password, or HTTP username and token/password. **Check connection** tests access, and **Push now** pushes local history on demand.

![Storage settings and snapshot pushes to remote Git](../images/settings-storage.png)

## Interface language

Under **Settings → Interface language**, English, Russian, German, Spanish and Simplified Chinese are available. The selected language applies immediately after saving and is shared by all users.

See also [Security](security.md), [Polling profiles](getting-started/profiles.md) and [Backup and restore](backup-restore.md).
