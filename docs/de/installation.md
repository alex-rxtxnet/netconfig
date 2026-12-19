# Installation

## Anforderungen

Verwenden Sie einen Linux-Host mit Docker Engine und Docker Compose v2. NetConfig speichert den dauerhaften Zustand in benannten Volumes. Sichern Sie vor Upgrades sowohl die Datenbank als auch den Snapshot-Verlauf.

## Docker Compose Schnellstart

Compose lädt das offizielle Image `rxtxnet/netconfig:latest` von Docker Hub. Erstellen Sie einen eindeutigen lokalen Hauptschlüssel; er wird weder in Git noch in das Image aufgenommen.

```bash
git clone https://github.com/alex-rxtxnet/netconfig.git
cd netconfig
openssl rand -hex 32 > master_key
chmod 444 master_key
docker compose up -d
```

Der Container stellt Web-UI und API über Port 8080 bereit und bindet `master_key` schreibgeschützt ein. Platzieren Sie ihn für den Produktionsbetrieb hinter einem HTTPS-Reverse-Proxy.

## Erster Administrator

Bei leeren Volumes erstellt Compose den initialen Administrator `admin/admin`. Melden Sie sich an und **ändern Sie dieses Passwort sofort**.

Um andere initiale Zugangsdaten zu wählen, setzen Sie sowohl `NETCONFIG_BOOTSTRAP_ADMIN` als auch `NETCONFIG_BOOTSTRAP_PASSWORD` vor dem ersten Start mit einer leeren Datenbank. Diese Variablen setzen niemals einen vorhandenen Benutzer oder eine vorhandene Datenbank zurück.

Die Volumes `netconfig-database` und `netconfig-snapshots` bewahren die Anwendungsdaten auf. Sichern Sie beide Volumes und `master_key`: Ohne den Schlüssel können verschlüsselte Zugangsdaten nicht wiederhergestellt werden.

## Upgrade

Behalten Sie denselben Hauptschlüssel und dieselben persistenten Volumes bei. Um eine bestimmte Version anstelle von `latest` festzulegen, setzen Sie `NETCONFIG_VERSION` vor dem Download:

```bash
export NETCONFIG_VERSION=v0.1.0
docker compose pull
docker compose up -d
```

## Lokale Entwicklung

NetConfig erfordert Go 1.26 oder neuer, Git und Node.js 22 für die Web-UI. Siehe [Entwicklung](development.md). Weiter: [Konfiguration](configuration.md).
