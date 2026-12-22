# Konfiguration

Die Betriebsparameter werden über die Weboberfläche mit einem `admin`-Konto konfiguriert. Geheimnisse von Geräten, Inventarquellen und externer Authentifizierung werden verschlüsselt gespeichert und nicht an den Browser zurückgegeben. Die illustrierte Einrichtung des ersten Geräts beschreibt [Erste Schritte](getting-started.md).

Die folgenden Bezeichnungen entsprechen der englischen Oberfläche auf den Bildschirmfotos.

## Inventarquellen

Öffnen Sie **Sources → Add source** und wählen Sie einen Typ:

- **CSV file** — eine Datei mit Trennzeichen auf dem Server oder im NetConfig-Container;
- **PostgreSQL**, **MySQL** oder **SQLite** — Inventar aus einer Datenbank;
- **NetBox** — über die NetBox-API abgerufene Geräte.

CSV- und SQLite-Pfade beziehen sich auf den NetConfig-Server, nicht auf den Computer des Administrators. Der Container benötigt Lesezugriff auf die Datei; fügen Sie bei Bedarf einen Read-only-Mount in Docker Compose hinzu. SQL-Quellen akzeptieren eine schreibgeschützte `SELECT`- oder `WITH`-Abfrage. Verwenden Sie ein eigenes Datenbankkonto mit den minimal erforderlichen Rechten.

Geben Sie für NetBox die Basis-URL ohne API-Pfad und ein Token mit Leserecht für Geräte an. Die NetBox-Feldzuordnung ist festgelegt: ID, Name, primäre IP, Hersteller und Modell. Verwenden Sie außerhalb eines isolierten Labors HTTPS; **Allow HTTP in the lab** überträgt das Token unverschlüsselt.

Ordnen Sie für CSV und SQL auf der Registerkarte **Field mapping** die Spaltennamen den Feldern **External ID**, **Device name**, **IP address**, **Vendor** und **Model** zu. Die externe ID muss innerhalb der Quelle stabil und eindeutig sein.

![Feldzuordnung der Inventarquelle](../images/source-device.png)

Auf der Registerkarte **Schedule** konfigurieren Sie:

- **Automatic synchronization** sowie Uhrzeit und Zeitzone der täglichen Synchronisierung;
- **Enable new devices** und **Enable returning devices** — aktiviert die Abfrage neuer und zurückkehrender Geräte automatisch;
- **If a device disappears** — deaktiviert die Abfrage oder markiert das Gerät nur als fehlend;
- **Source active** — schließt die Quelle vorübergehend von der Synchronisierung aus, ohne ihre Einstellungen zu löschen.

**Save** speichert die Quelle. **Preview** speichert sie, startet die Synchronisierung und öffnet das importierte Inventar. Jede Quelle verwaltet nur ihre eigenen Datensätze. Bei einem Fehler oder unvollständigen Daten wird das aktive Inventar nicht ersetzt. Eine deaktivierte Abfrage erhält den Konfigurationsverlauf.

## Zugangsdaten

Erstellen Sie unter **Credentials → Login groups** eine Gruppe mit permanenter **Group ID**, verständlichem **Display name** sowie Benutzername und Passwort des Geräts. Die ID kann nach dem Erstellen nicht geändert werden. Ein leeres Passwortfeld behält beim Bearbeiten den bisherigen Wert bei.

![Formular für Gerätezugangsdaten](../images/credentials.png)

Benötigen Befehle einen privilegierten Modus, öffnen Sie **Credentials → Enable passwords** und erstellen eine geordnete Passwortgruppe. Die Passwörter werden von oben nach unten bis zum ersten Erfolg ausprobiert. Die Enable-Passwortgruppe wird im Abfrageprofil ausgewählt, nicht in der Zuweisungsregel.

## Zuweisungsregeln

Öffnen Sie **Assignment rules → Add** und konfigurieren Sie:

- **Scope**, **Vendor from source** und **Comma-separated models** — Übereinstimmungsbedingungen;
- **Polling command profile** — Befehle und Ausgabeverarbeitung;
- **Credential group** — Zugangsdaten für die Verbindung;
- **Connection methods** — geordnete Liste aus SSH, Telnet oder SSH via jump host mit Ports;
- **Priority** — niedrigere Werte werden zuerst geprüft; die erste passende Regel gilt.

![Zuweisungsregel und Verbindungsmethoden](../images/assignment-rule.png)

Verbindungsmethoden werden von oben nach unten bis zum ersten Erfolg ausprobiert. Erstellen Sie für **SSH via jump host** zuerst einen Server unter **SSH jump host**. Synchronisieren Sie nach einer Regeländerung die Quelle erneut: Allein durch das Speichern des Formulars werden vorhandene Zuweisungen nicht neu berechnet.

Das Inventar ist schreibgeschützt. Gerätezuweisungen werden durch Regeln und Synchronisierung geändert, nicht durch Bearbeiten einer Gerätezeile.

## Abfrageeinstellungen

Konfigurieren Sie unter **Settings → Execution**:

- **Concurrent devices** — 1 bis 100 gleichzeitige Geräte;
- **Connection, seconds** — 1 bis 300 Sekunden pro Verbindungsmethode;
- **Entire run, seconds** — 30 bis 3600 Sekunden für den gesamten Lauf einschließlich Batch-Verbindungen;
- **Retry attempts** — 0 bis 5 Wiederholungen nach einem fehlgeschlagenen Lauf; null bedeutet einen Versuch.

Ein Gerät kann nicht von zwei Läufen gleichzeitig abgefragt werden. Ein Profil kann eine lange Befehlsliste auf mehrere Sitzungen aufteilen.

**Settings → Global polling schedule** fragt alle aktiven Geräte täglich zur angegebenen Uhrzeit und Zeitzone ab. Inventarquellen werden dabei nicht synchronisiert; deren Zeitpläne werden separat unter **Sources** konfiguriert. Die manuelle Abfrage bleibt bei aktivem Zeitplan verfügbar.

![Ausführung, Sprache und Abfragezeitplan](../images/settings-execution.png)

## Speicher und Remote-Git

SQLite speichert Inventar, Benutzer, Einstellungen und Laufstatistiken. Das Git-Verzeichnis speichert rohe und verarbeitete Snapshots mit Versionsverlauf.

Unter **Settings → Storage** können Sie die SQLite- und Git-Pfade ändern. Vorhandene Dateien werden nicht automatisch verschoben. Wählen Sie nach dem Speichern **Restart and apply** und bestätigen Sie den Neustart; aktive Abfragen werden unterbrochen. Bis zum Neustart gelten die bisherigen Pfade.

Ist **Push new snapshots to remote Git** aktiviert, erfolgt nach jedem neuen lokalen Commit ein Push. Ein Fehler beim Remote-Push löscht den lokalen Snapshot nicht. Geben Sie eine URL ohne Zugangsdaten, einen Branch und eine Authentifizierungsmethode an: privater SSH-Schlüssel, SSH-Passwort oder HTTP-Benutzername und Token/Passwort. **Check connection** prüft den Zugriff, **Push now** überträgt den lokalen Verlauf bei Bedarf.

![Speicher und Push der Snapshots zu Remote-Git](../images/settings-storage.png)

## Sprache der Oberfläche

Unter **Settings → Interface language** stehen Englisch, Russisch, Deutsch, Spanisch und vereinfachtes Chinesisch zur Verfügung. Die ausgewählte Sprache gilt sofort nach dem Speichern und für alle Benutzer.

Siehe auch [Sicherheit](security.md), [Abfrageprofile](getting-started/profiles.md) und [Sichern und Wiederherstellen](backup-restore.md).
