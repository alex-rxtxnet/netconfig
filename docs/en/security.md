# Security

## Master key

NetConfig encrypts device passwords, tokens and other saved secrets with AES-256-GCM. The 32-byte master key is represented by 64 hexadecimal characters. Keep an independent protected copy: backups do not contain the master key, and encrypted secrets cannot be recovered without it.

Two startup modes are available:

- `file` reads an existing key from `MASTER_KEY_FILE`, a container secret or a systemd credential and starts automatically. This is the default mode.
- `manual` leaves the service locked after every restart until an administrator enters the key in the initial Web UI form. Unlocking secrets does not replace user authentication.

Select the next mode under **Settings → Security**. A restart is required. The current key is never displayed. To switch from manual to file mode, provide the file containing the same key; NetConfig verifies a stored key check before accepting the setting.

Protect the systemd key file with `root:root` ownership and permissions `0600`. For the Docker Compose bind mount, use permissions `0444` so the unprivileged container can read it. Do not commit the key to Git. A reverse proxy with HTTPS is the administrator's deployment responsibility and is strongly recommended before entering credentials or a master key.

## Users and roles

Local passwords are hashed with Argon2id. Sessions are server-side, expire after 12 hours and use `HttpOnly` and `SameSite=Strict` cookies. Enable secure cookies when using HTTPS.

Roles are `viewer` for read access, `operator` for read access and manual polling, and `admin` for configuration, inventory and user management. LDAP and RADIUS servers can participate in an ordered authentication chain. Group or attribute mappings assign roles; optional TOTP is configured per method.

## Device connections

Prefer SSH with verified host keys. Telnet, insecure host-key checks, HTTP and disabled TLS verification are intended only for isolated test environments. Jump-host verification is configured separately from target-device verification.

Audit logs record sign-ins, configuration changes and polling activity without storing passwords or tokens. See [Backup and restore](backup-restore.md) for key requirements during recovery.
