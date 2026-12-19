# Backup and restore

NetConfig has two independent storage components:

- SQLite contains inventory, users, settings and polling statistics.
- Git contains snapshot files and configuration change history.

Download both under **Settings → Storage**. Archives are generated in a temporary directory and are not retained on the server. There is no automatic backup schedule or rotation. SQLite archives contain sensitive data; store them securely. Neither archive contains the master key.

## Consistent backup

For routine operation, download SQLite and Git archives close together and record the release version. Keep the original master key in a separate protected location. Remote Git is not a replacement for the SQLite backup.

## Restore

Restoration replaces only the selected component and does not create a safety copy. Download current backups first.

1. Stop active work and select the matching archive type.
2. Restore SQLite or Git through the storage panel.
3. Wait for the service to restart and unlock it with the original key if manual mode is active.
4. Review the consistency report for device IDs present only in SQLite or only in Git.
5. Check users, settings, recent runs, snapshot previews and a manual device poll.

A wrong key is rejected by the stored key check. If the key is lost, existing encrypted secrets cannot be decrypted; restoring configuration files alone does not recover them.

## Before upgrades

Back up both components, preserve volumes and record image tags. Test recovery on an isolated environment before relying on it. Do not delete the previous installation until health, authentication, history and polling have been verified. See [Installation](installation.md) and [Security](security.md).
