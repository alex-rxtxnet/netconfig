# Docker Compose

Run these commands from the repository root. The root `docker-compose.yml` pulls the published `rxtxnet/netconfig` image and serves the Web UI and API on port 8080.

```bash
git clone https://github.com/alex-rxtxnet/netconfig.git
cd netconfig
openssl rand -hex 32 > master_key
chmod 444 master_key
docker compose up -d
```

The `master_key` file is mounted read-only. Do not commit it to Git or pass the master key through an environment variable. Keep an independent protected backup: database and snapshot backups do not contain the key, and encrypted credentials cannot be recovered without it.

With empty volumes, the initial administrator is `admin/admin`. Sign in at `http://localhost:8080` and change this password immediately. Use an HTTPS reverse proxy in production.

SQLite and Git snapshot history persist in the named volumes `netconfig-database` and `netconfig-snapshots`. To change the release, set `NETCONFIG_VERSION` before `docker compose pull` and `docker compose up -d`.
