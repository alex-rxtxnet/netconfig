# NetConfig

Network device configuration backups and change history.

NetConfig collects device output over SSH and Telnet, stores configuration snapshots in Git, shows diffs and clearly distinguishes changed, unchanged, partial and failed polls. A single container serves the Web UI and API.

## Quick start

Download the repository's `docker-compose.yml`, then run:

```bash
git clone https://github.com/alex-rxtxnet/netconfig.git
cd netconfig
openssl rand -hex 32 > master_key
chmod 444 master_key
docker compose up -d
```

Open `http://localhost:8080` and sign in with `admin/admin`. **Change the default password immediately.** Use an HTTPS reverse proxy for production.

The `netconfig-database` and `netconfig-snapshots` volumes preserve application data. Back up both volumes and `master_key`; encrypted credentials cannot be restored without the original key.

## Tags

- `v0.1.0`: first public release.
- `latest`: convenience tag pointing to the newest published release.

Pin a version for reproducible installations.

## Documentation and support

See the [repository README](https://github.com/alex-rxtxnet/netconfig) for installation, configuration, security, backup and restore documentation. Use [GitHub Issues](https://github.com/alex-rxtxnet/netconfig/issues) for bug reports. Distributed under the PolyForm Noncommercial License 1.0.0.
