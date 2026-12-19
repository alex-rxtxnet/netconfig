# Installation

## Requirements

Use a Linux host with Docker Engine and Docker Compose v2. NetConfig stores persistent state in named volumes. Back up both the database and snapshot history before upgrades.

## Docker Compose quick start

The Compose file pulls the official `rxtxnet/netconfig:latest` image from Docker Hub. Create a unique local master key; it is never committed to Git or included in the image.

```bash
git clone https://github.com/alex-rxtxnet/netconfig.git
cd netconfig
openssl rand -hex 32 > master_key
chmod 444 master_key
docker compose up -d
```

The container serves the Web UI and API on port 8080 and mounts `master_key` read-only. Put it behind your HTTPS reverse proxy for production use.

## First administrator

With empty volumes, Compose creates the initial administrator `admin/admin`. Sign in and **change this password immediately**.

To choose different initial credentials, set both `NETCONFIG_BOOTSTRAP_ADMIN` and `NETCONFIG_BOOTSTRAP_PASSWORD` before the first start with an empty database. These variables never reset an existing user or database.

The `netconfig-database` and `netconfig-snapshots` volumes preserve application data. Back up both volumes and `master_key`: encrypted credentials cannot be restored if the key is lost.

## Upgrade

Keep the same master key and persistent volumes. To pin a specific release instead of `latest`, set `NETCONFIG_VERSION` before pulling:

```bash
export NETCONFIG_VERSION=v0.1.0
docker compose pull
docker compose up -d
```

## Local development

NetConfig requires Go 1.26 or newer, Git and Node.js 22 for the Web UI. See [Development](development.md). Next: [Configuration](configuration.md).
