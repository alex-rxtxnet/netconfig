# systemd installation

Run the build commands from the repository root on a Linux host with Go 1.26, Node.js 22 and npm. These instructions install the binary, Web UI, persistent data directories and the supplied unit.

```bash
go build -o netconfigd ./cmd/netconfigd
npm ci --prefix web
npm run build --prefix web

sudo useradd --system --home /var/lib/netconfig --shell /usr/sbin/nologin netconfig
sudo install -d -m 0755 /opt/netconfig/web /etc/netconfig
sudo install -d -o netconfig -g netconfig -m 0750 /var/lib/netconfig/data
sudo install -m 0755 netconfigd /usr/local/bin/netconfigd
sudo cp -a web/dist/. /opt/netconfig/web/
openssl rand -hex 32 | sudo tee /etc/netconfig/netconfig_master_key > /dev/null
sudo chown root:root /etc/netconfig/netconfig_master_key
sudo chmod 0600 /etc/netconfig/netconfig_master_key
sudo install -m 0644 deploy/systemd/netconfigd.service /etc/systemd/system/netconfigd.service
sudo systemctl daemon-reload
sudo systemctl enable --now netconfigd
curl --fail http://127.0.0.1:8080/healthz
```

The unit serves only `127.0.0.1:8080`; configure an HTTPS reverse proxy for external access. It loads the key through `LoadCredential`, serves the UI from `/opt/netconfig/web`, and stores the database, snapshots and storage configuration under `/var/lib/netconfig`.

With an empty database, sign in with `admin/admin` and change the password immediately. Keep an independent protected copy of the master key: it is not included in backups, and encrypted credentials cannot be recovered without it.
