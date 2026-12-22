# Interface reference

The left navigation separates daily operations from administration. The roles below are `viewer`, `operator` and `admin`. Section and button labels match the English interface shown in the screenshots. Read access never reveals saved device secrets.

## Devices

**Devices** displays active devices, addresses, vendors, models, assigned profiles, and the time and result of the last poll. The search field filters inventory by name, ID or address. Column headings change sorting, and the footer controls pagination.

Select a device to open a separate history tab. It provides manual polling, connection attempts, command results, saved snapshots and version comparison. Several open devices remain in tabs next to **Devices**.

![Device and polling history](../images/netconfig-overview.png)

- `viewer`: view devices, history, snapshots and comparisons;
- `operator`: additionally start a run with **Poll now**;
- `admin`: the same operational actions; assignments are changed through rules.

In run details, **Device connection** shows the methods tried, port, stage and error. **Command results** shows each command's status and session number. **Snapshot and diff** opens saved versions of a particular command.

## Search

**Search** looks for text in configurations that have already been collected and does not connect to devices. Two modes are available:

- **Current snapshots** — the latest saved snapshots;
- **History** — Git versions with optional **From** and **To** date limits.

Enter **Search text**, optionally select a device and **Command / file**, then choose **Search**. Each result shows the device, file, line, excerpt and version date. Select a row to open the snapshot at the matching line. **Previous** and **Next** page through results; an incomplete-result warning means that you should narrow the filters.

All roles can search and open available results.

![Search across current snapshots and Git history](../images/search.png)

## Logs

**Logs** displays application and audit events: sign-ins, administrative changes, synchronizations, polls and errors. Search covers the user, object and event. Columns can be sorted and pages navigated.

- `viewer`, `operator` and `admin`: view logs;
- log management and clearing are not available through the Web UI.

Connection and command errors are easier to investigate in the run details of the relevant device, which retain the stage, transport and result of each command.

![Application and audit event log](../images/logs.png)

## Settings

**Settings** contains interface language, execution parameters, the global daily schedule, master key mode, SQLite and Git paths, remote Git, backup and restore. This section is available only to `admin`.

**Save** stores the form. Polling parameters and language apply immediately. Changing storage paths requires **Restart and apply**; existing files are not moved automatically. Changing master key mode applies after the service or container restarts.

![Execution settings, language and polling schedule](../images/settings-execution.png)

For remote Git, **Check connection** and **Push now** are available. Backup and restore are described in a [separate guide](backup-restore.md).

## Sources

**Sources** imports inventory from CSV, PostgreSQL, MySQL, SQLite or NetBox. This section is available only to `admin`.

- **Connection** defines the type and connection parameters;
- **Field mapping** maps CSV or SQL columns; NetBox mapping is fixed;
- **Schedule** controls daily synchronization and policies for new, returning and missing devices.

![Inventory source field mapping](../images/source-device.png)

**Save** stores the source without opening the imported inventory. **Preview** saves and synchronizes the source, then opens the inventory. CSV and SQLite paths refer to the NetConfig server, not the administrator's computer.

## Credentials

**Credentials** is available only to `admin` and contains two tabs:

- **Login groups** — reusable device usernames and passwords;
- **Enable passwords** — ordered groups of privileged-mode passwords.

![Device credential group form](../images/credentials.png)

The group ID is permanent; the display name and secrets can be changed. An empty secret field during editing preserves the current value. A saved password is never shown in the browser again.

## SSH jump host

**SSH jump host** configures an intermediate SSH server for devices that cannot be reached directly from the NetConfig server. This section is available only to `admin`.

Password and private SSH key authentication with an optional passphrase are supported. **Test connection** connects only to the jump host and does not contact the network device. After creating a server, select **SSH via jump host** and that server in the assignment rule. The current host-key verification limitation is described in [Security](security.md).

## Profiles

**Profiles** defines commands, output files, timeouts, prompt patterns, interactive CLI and enable mode. This section is available only to `admin`.

- **Commands per session**, **Delay between sessions** and **Maximum sessions** split a long poll across several connections;
- **Replacements** masks volatile or sensitive values;
- **Output post-processing** configures optional output parsing into a table;
- **Test** checks the edited profile on a selected device without snapshots or Git commits.

![Example device polling profile](../images/profile-mikrotik.png)

Changes apply to new polls after **Save**; existing snapshots do not change. See [Polling profiles](getting-started/profiles.md) for details.

## Assignment rules

**Assignment rules** associates inventory records with a profile, credential group and ordered connection methods. This section is available only to `admin`.

A rule considers source, vendor and a comma-separated model list. Lower **Priority** values are evaluated first, and the first match applies. **Add method** adds a fallback method, and arrows change the order. After changing a rule, synchronize the source to apply it to imported devices.

![Assignment rule and connection methods](../images/assignment-rule.png)

## Access

**Access** is available only to `admin` and contains four tabs:

- **Accounts** — create local users, change passwords, roles and active state, and delete selected records;
- **LDAP** — directory servers, group-to-role mappings, testing and synchronization;
- **RADIUS** — UDP servers, shared secrets and `Class` or `Filter-Id` role mappings;
- **Sign-in policy** — the order of Local, LDAP and RADIUS, allowed methods and separate TOTP requirements for each.

![Sign-in policy and TOTP requirements](../images/sign-in-policy.png)

The minimum local password length is 12 characters. Detailed configuration is provided in [Security](security.md).

## Statistics

**Statistics** is available to all roles and refreshes automatically every 30 seconds. **Refresh** updates data on demand. You can select **24 hours**, **7 days** or **30 days**.

Cards show the number of devices, successful and problematic states, and devices without completed polls. Below are total runs, polls with changes, daily trends, error categories and problematic devices. Selecting a problematic device opens its history.

![Device, polling and error statistics](../images/statistics.png)

## Poll time and snapshot change time

**Last poll** shows the latest poll. A snapshot version records when particular content was saved. If the poll time is newer but the version is unchanged, NetConfig successfully checked the device and found no changes.

| Result | Meaning |
| --- | --- |
| **Not polled yet** | The device has no completed poll yet. |
| **Data received** | Commands completed; collected content is unchanged. |
| **Data received, changes detected** | Commands completed and a new configuration version was saved. |
| **Not all data received** | Some commands failed; inspect individual command results. |
| **Could not retrieve data** | No usable result was obtained; inspect connection attempts and the error category. |
| **Polling cancelled** | The run was cancelled; this result does not replace the saved configuration. |

For the complete initial setup sequence, see [Getting started](getting-started.md).
