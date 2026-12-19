# NetConfig

NetConfig is a network configuration backup and auditing application. It collects device output over SSH and Telnet, shows clear polling results, stores operational metadata through GORM and versions configuration snapshots in Git.

## Features

- Declarative YAML polling profiles with interactive CLI, enable mode and batched reconnections.
- Current snapshots, raw output, parsed tables and side-by-side Git diffs.
- Explicit results for unchanged data, changes, partial collection and connection or command failures.
- CSV, PostgreSQL and NetBox inventory sources with assignment rules.
- Encrypted credentials, local users, LDAP, RADIUS, roles and optional TOTP.
- Independent SQLite and Git backup and restore.
- English, Russian, German, Spanish and Simplified Chinese interfaces.

## Docker Compose

Use the root `docker-compose.yml` with the image published to Docker Hub. The single container serves both the Web UI and API:

```bash
git clone https://github.com/alex-rxtxnet/netconfig.git
cd netconfig
openssl rand -hex 32 > master_key
chmod 444 master_key
docker compose up -d
```

Open `http://localhost:8080` and sign in with `admin/admin`. Change this password immediately. To choose different bootstrap credentials, set both `NETCONFIG_BOOTSTRAP_ADMIN` and `NETCONFIG_BOOTSTRAP_PASSWORD` before the first start with empty volumes. Existing volumes are never reset by these variables. Use an HTTPS reverse proxy for production.

See the [installation guide](docs/en/installation.md) for persistent storage, upgrades and first sign-in.

## Documentation

[English](docs/en/index.md) · [Русский](docs/ru/index.md) · [Deutsch](docs/de/index.md) · [Español](docs/es/index.md) · [简体中文](docs/zh-CN/index.md)

Guides cover [configuration](docs/en/configuration.md), [security](docs/en/security.md), [backup and restore](docs/en/backup-restore.md), [polling profiles](docs/en/profiles.md) and [development](docs/en/development.md).

## Development

Requirements: Go 1.26 or newer, Node.js 22, Git and Docker for container builds.

```bash
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
npm ci --prefix web
npm test --prefix web
npm run build --prefix web
```

Do not commit real credentials, master keys, databases, device inventory or collected configurations.
