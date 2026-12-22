# Backup and restore

NetConfig uses two independent stores:

- SQLite — inventory, users, settings and polling statistics;
- Git — snapshot files and configuration change history.

Under **Settings → Storage**, choose **Download SQLite backup** and **Download Git backup**. The browser downloads two independent archives. They are created in a temporary directory and are not retained on the server. There is no automatic backup schedule or rotation.

![Downloading archives and restoring SQLite and Git](../images/settings-backup.png)

The SQLite archive contains sensitive data and encrypted secrets, so store it securely. Neither archive contains the master key: keep it separately.

## Consistent backup

For routine backups, download the SQLite and Git archives with minimal delay between them and record the NetConfig version. Keep the original master key separately in a protected location. Remote Git does not replace the SQLite backup.

## Restore

Restoration replaces only the selected component and does not automatically create a safety copy. Download the current archives first. The maximum uploaded archive size is 512 MiB, and its type must match the selected store.

1. Stop active work and wait for current polls to finish.
2. Under **Configuration and statistics (SQLite)** or **Snapshot history (Git)**, choose **Choose archive** and select the corresponding file.
3. Confirm replacement with **Restore SQLite** or **Restore Git**. NetConfig validates the archive and SQLite integrity or Git repository, replaces the selected store and restarts the service.
4. Wait for the service to become available and sign in again. If manual mode is enabled, unlock the store with the original key first.
5. Review the **SQLite and Git consistency after restore** report: it lists device IDs present only in SQLite or only in Git. Inconsistencies are not corrected automatically.
6. Check users, settings, recent runs, snapshot viewing and manual polling.

Restoration itself does not verify that the SQLite archive belongs to the current master key. At startup, NetConfig verifies the installation key; an incorrect key cannot unlock secrets. Even after a successful startup, test a device connection and external services. If the key is lost, existing encrypted secrets cannot be decrypted; restoring configuration files alone does not recover them.

## Before upgrading

Back up both components, preserve the volumes and record image tags. Test recovery in an isolated environment before relying on it. Do not delete the previous installation until operation, authentication, history and polling have been verified.

See [Installation](installation.md) and [Security](security.md).
