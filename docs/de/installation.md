# Installation

## Anforderungen

Für die Installation werden Linux und Docker Compose benötigt. NetConfig speichert seinen dauerhaften Zustand in benannten Volumes. Erstellen Sie vor einem Upgrade [Sicherungen](backup-restore.md) der Datenbank und des Snapshot-Verlaufs.

## Installation

Docker Compose lädt das offizielle Image `rxtxnet/netconfig:latest` von Docker Hub. Erstellen Sie einen eindeutigen lokalen Hauptschlüssel; er gelangt weder in Git noch in das Image.

```bash
git clone https://github.com/alex-rxtxnet/netconfig.git
cd netconfig
openssl rand -hex 32 > master_key
chmod 444 master_key
docker compose up -d
```

## Erste Anmeldung

Öffnen Sie `http://localhost:8080` auf dem Docker-Host oder `http://<Server-Adresse>:8080` aus Ihrem Netzwerk. Docker Compose bindet `master_key` schreibgeschützt ein und verwendet die persistenten Volumes `netconfig-database` und `netconfig-snapshots`.

Bei einer leeren Datenbank erstellt Docker Compose den initialen Administrator `admin/admin`. Melden Sie sich an und **ändern Sie dieses Passwort sofort** gemäß der [Anleitung für die ersten Schritte](getting-started.md).

Um andere initiale Zugangsdaten festzulegen, erstellen Sie vor dem ersten Start eine `.env`-Datei im Projektverzeichnis:

```dotenv
NETCONFIG_BOOTSTRAP_ADMIN=admin
NETCONFIG_BOOTSTRAP_PASSWORD=XXXXXXX
```

Ersetzen Sie `XXXXXXX` durch ein eigenes eindeutiges Passwort. Beide Variablen müssen gemeinsam angegeben werden. Sie gelten nur bei einer leeren Datenbank und setzen niemals einen vorhandenen Benutzer zurück. Veröffentlichen Sie `.env` nicht.

## HTTPS

Für HTTPS leiten Sie einen Reverse-Proxy an den HTTP-Port `8080` von NetConfig weiter. TLS und zusätzliche Variablen müssen nicht innerhalb der Anwendung konfiguriert werden. Der Reverse-Proxy muss den Standard-Header `X-Forwarded-Proto` senden; bei dem Wert `https` versieht NetConfig das Session-Cookie automatisch mit dem Flag `Secure`.

## Hauptschlüssel und Daten

Sichern Sie beide Speicher und bewahren Sie `master_key` zusätzlich separat auf: Ohne den Schlüssel können verschlüsselte Zugangsdaten nicht wiederhergestellt werden. Fügen Sie `master_key` und `.env` nicht zu Git hinzu.

Weiter: [Erste Schritte](getting-started.md) und [Konfiguration](configuration.md).
