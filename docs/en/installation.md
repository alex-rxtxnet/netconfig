# Installation

## Requirements

Installation requires Linux and Docker Compose. NetConfig stores persistent state in named volumes. Before upgrading, create [backups](backup-restore.md) of the database and snapshot history.

## Installation

Docker Compose pulls the official `rxtxnet/netconfig:latest` image from Docker Hub. Create a unique local master key; it is not included in Git or the image.

```bash
git clone https://github.com/alex-rxtxnet/netconfig.git
cd netconfig
openssl rand -hex 32 > master_key
chmod 444 master_key
docker compose up -d
```

## First sign-in

Open `http://localhost:8080` on the Docker host or `http://<server-address>:8080` from your network. Docker Compose mounts `master_key` read-only and uses the persistent volumes `netconfig-database` and `netconfig-snapshots`.

With an empty database, Docker Compose creates the initial administrator `admin/admin`. Sign in and **change this password immediately** by following the [getting-started guide](getting-started.md).

To choose different initial credentials, create a `.env` file in the project directory before the first start:

```dotenv
NETCONFIG_BOOTSTRAP_ADMIN=admin
NETCONFIG_BOOTSTRAP_PASSWORD=XXXXXXX
```

Replace `XXXXXXX` with your own unique password. Both variables are required together. They apply only to an empty database and never reset an existing user. Do not publish `.env`.

## HTTPS

For HTTPS, point a reverse proxy at the NetConfig HTTP port `8080`. TLS and additional variables do not need to be configured inside the application. The reverse proxy must send the standard `X-Forwarded-Proto` header; when its value is `https`, NetConfig automatically sets the `Secure` flag on the session cookie.

## Master key and data

Back up both stores and keep a separate copy of `master_key`: encrypted credentials cannot be recovered if the key is lost. Do not add `master_key` or `.env` to Git.

Next: [Getting started](getting-started.md) and [Configuration](configuration.md).
