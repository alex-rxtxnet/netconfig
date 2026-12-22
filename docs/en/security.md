# Security

## Master key

NetConfig encrypts device passwords, tokens and other saved secrets with AES-256-GCM. The master key is 32 bytes long and is written as 64 hexadecimal characters. Keep an independent protected copy: backup archives do not contain it, and encrypted secrets cannot be recovered without it.

Two startup modes are available:

- `file` — the default mode. NetConfig reads an existing key from `MASTER_KEY_FILE`, a container secret or a systemd credential and starts automatically.
- `manual` — after every restart, the service remains locked until an administrator enters the key in the separate **Unlock secret storage** form. Normal user sign-in is still required after unlocking.

The mode is selected under **Settings → Security** and applies after a restart. The current key is never displayed and is not changed by this setting. To switch from manual to file mode, provide the absolute path to a file containing the same key: NetConfig verifies it before saving.

![Selecting the master key source](../images/settings-security.png)

For systemd, set the key file owner to `root:root` and permissions to `0600`. For a Docker Compose bind mount, use `0444` so the unprivileged container can read the key. Do not add the key to Git or store it only inside a database backup.

## HTTPS and sessions

For HTTPS, point a reverse proxy at the NetConfig HTTP port `8080`. TLS does not need to be configured inside the application.

The reverse proxy must send the standard `X-Forwarded-Proto` header. When its value is `https`, NetConfig automatically sets the `Secure` flag on the session cookie; for direct HTTP, the flag is not set so that sign-in continues to work on an isolated stand.

Sessions are stored on the server, expire after 12 hours and use `HttpOnly` and `SameSite=Strict` cookies. Signing out terminates the server session.

## Local users and roles

Local passwords are hashed with Argon2id; the minimum length of a new password is 12 characters. Under **Access → Accounts**, an administrator can create a user, change the role and password, disable an account or delete selected users. An existing username cannot be edited. An empty **New password** field preserves the previous password.

![Editing a local user](../images/change-password.png)

Available roles:

- `viewer` — devices, history, snapshots, search, logs and statistics;
- `operator` — `viewer` capabilities and manual polling through **Poll now**;
- `admin` — all operational actions and administration.

NetConfig prevents deleting, disabling or removing the role of the last active administrator. Before changing your own account, ensure that another working administrator remains.

## LDAP

Open **Access → LDAP → Add** and complete:

- **Name** and **Priority** — the server name and evaluation order; lower priorities are checked earlier;
- **URL** — `ldaps://server:636` for a protected connection, or `ldap://server:389` only on a trusted stand;
- **Base DN** — the root of the user search;
- **Bind DN** and **Bind DN password** — the service account used for searches; an empty Bind DN enables anonymous access;
- **User filter** and **Username attribute** — the entry filter and sign-in name attribute;
- **Groups and roles** — the full group DN, an `=` sign and the role `admin`, `operator` or `viewer`, one mapping per line;
- **Default role** — the role used when no group mapping matches;
- **Synchronization interval, sec.** — the local-account refresh period; `0` disables automatic synchronization;
- **Server participates in authentication chain** — enables the server without deleting its settings.

Example group mappings:

```text
cn=netconfig-admins,ou=groups,dc=example,dc=local=admin
cn=netconfig-viewers,ou=groups,dc=example,dc=local=viewer
```

![LDAP connection form and group-to-role mappings](../images/access-ldap.png)

**Test connection** checks the parameters entered in the form and shows the number of users found. **Save server** stores the server. **Synchronize now** refreshes local accounts from saved LDAP servers. An empty Bind DN password during editing preserves the previous secret. Do not enable **Do not verify TLS certificate** on a production network.

## RADIUS

Under **Access → RADIUS → Add**, enter a name, the server UDP address and port, usually `1812`, the shared secret, priority, timeout and default role. RADIUS uses UDP and does not replace protected transport: do not send authentication traffic across an untrusted network.

To assign roles, the server must return the `Class` or `Filter-Id` attribute in an `Access-Accept` response. Under **Class / Filter-Id → role**, enter the attribute value and role separated by `=`, one mapping per line:

```text
netconfig-admin=admin
netconfig-viewer=viewer
```

![RADIUS connection form and attribute-to-role mappings](../images/access-radius.png)

After saving, use **Test credentials**: the check sends the specified test credentials to the saved RADIUS server and does not change the local account. An empty shared secret during editing preserves the previous value.

## Sign-in order and TOTP

Under **Access → Sign-in policy**, enable the allowed **Local**, **LDAP** and **RADIUS** methods, arrange their evaluation order and choose **Save policy**. The first successful method completes authentication. Separate LDAP and RADIUS server priorities apply within their respective methods.

![Sign-in method order and TOTP requirements](../images/sign-in-policy.png)

**Require TOTP** can be enabled independently for each method. At the first sign-in, the user scans a QR code in an authenticator application and confirms a six-digit code; later sign-ins require only the current code. Do not disable local sign-in until the external method and a backup administrator account have been tested.

## Device and Git connections

Prefer SSH over Telnet: Telnet transmits credentials and command output without encryption. HTTP for NetBox or remote Git, and disabled TLS verification, are intended only for isolated stands.

**Important:** in the current Web UI, target devices and SSH jump hosts support only `insecure` mode without SSH host-key verification. SSH encrypts the connection but does not protect against device impersonation. Use such connections only on a trusted network or isolated stand; do not describe this mode as device authentication.

## Logs and backups

**Logs** records sign-ins, administrative changes, synchronizations and polls without storing passwords or tokens. Logs are available read-only to all roles. Errors for a particular connection are easier to investigate in the device run details.

![Application and audit event log](../images/logs.png)

SQLite archives contain sensitive data and encrypted secrets but not the master key. Key requirements during recovery are described in [Backup and restore](backup-restore.md).
