# Referenz der Benutzeroberfläche

Die linke Navigation trennt den täglichen Betrieb von der Administration. Im Folgenden werden die Rollen `viewer`, `operator` und `admin` verwendet. Die Bezeichnungen von Bereichen und Schaltflächen entsprechen der englischen Oberfläche auf den Bildschirmfotos. Lesezugriff gibt gespeicherte Gerätegeheimnisse niemals preis.

## Devices

**Devices** zeigt aktive Geräte, Adressen, Hersteller, Modelle, zugewiesene Profile sowie Zeitpunkt und Ergebnis der letzten Abfrage. Das Suchfeld filtert das Inventar nach Name, ID oder Adresse. Spaltenüberschriften ändern die Sortierung, die Fußzeile steuert die Seitennavigation.

Wählen Sie ein Gerät, um eine separate Registerkarte mit seinem Verlauf zu öffnen. Dort stehen manuelle Abfrage, Verbindungsversuche, Befehlsergebnisse, gespeicherte Snapshots und Versionsvergleiche zur Verfügung. Mehrere geöffnete Geräte bleiben als Registerkarten neben **Devices** erhalten.

![Gerät und Abfrageverlauf](../images/netconfig-overview.png)

- `viewer`: Geräte, Verlauf, Snapshots und Vergleiche anzeigen;
- `operator`: zusätzlich einen Lauf über **Poll now** starten;
- `admin`: dieselben operativen Aktionen; Zuweisungen werden über Regeln geändert.

In den Lauf-Details zeigt **Device connection** die ausprobierten Methoden, Port, Phase und Fehler. **Command results** zeigt Status und Sitzungsnummer jedes Befehls. **Snapshot and diff** öffnet gespeicherte Versionen eines bestimmten Befehls.

## Search

**Search** sucht Text in bereits erfassten Konfigurationen und verbindet sich nicht mit Geräten. Zwei Modi sind verfügbar:

- **Current snapshots** — die zuletzt gespeicherten Snapshots;
- **History** — Git-Versionen mit optionaler Begrenzung des Zeitraums über **From** und **To**.

Geben Sie **Search text** ein, wählen Sie optional ein Gerät und **Command / file** und klicken Sie auf **Search**. Das Ergebnis zeigt Gerät, Datei, Zeile, Ausschnitt und Versionsdatum. Wählen Sie eine Zeile, um den Snapshot an der gefundenen Zeile zu öffnen. **Previous** und **Next** blättern durch die Ergebnisse; eine Warnung vor unvollständigen Ergebnissen bedeutet, dass Sie die Filter eingrenzen sollten.

Alle Rollen können suchen und verfügbare Ergebnisse öffnen.

![Suche in aktuellen Snapshots und im Git-Verlauf](../images/search.png)

## Logs

**Logs** zeigt Anwendungs- und Audit-Ereignisse: Anmeldungen, administrative Änderungen, Synchronisierungen, Abfragen und Fehler. Die Suche umfasst Benutzer, Objekt und Ereignis. Spalten können sortiert und Seiten durchblättert werden.

- `viewer`, `operator` und `admin`: Protokolle anzeigen;
- Verwaltung und Löschen der Protokolle sind über die Weboberfläche nicht verfügbar.

Verbindungs- und Befehlsfehler lassen sich besser in den Lauf-Details des jeweiligen Geräts untersuchen: Dort bleiben Phase, Transport und Ergebnis jedes Befehls erhalten.

![Anwendungs- und Audit-Ereignisprotokoll](../images/logs.png)

## Settings

**Settings** enthält Sprache der Oberfläche, Ausführungsparameter, den globalen Tagesplan, den Hauptschlüsselmodus, SQLite- und Git-Pfade, Remote-Git sowie Sicherung und Wiederherstellung. Der Bereich ist nur für `admin` verfügbar.

**Save** speichert das Formular. Abfrageparameter und Sprache gelten sofort. Das Ändern der Speicherpfade erfordert **Restart and apply**; vorhandene Dateien werden nicht automatisch verschoben. Eine Änderung des Hauptschlüsselmodus gilt nach dem Neustart des Dienstes oder Containers.

![Ausführung, Sprache und Abfragezeitplan](../images/settings-execution.png)

Für Remote-Git stehen **Check connection** und **Push now** zur Verfügung. Sicherung und Wiederherstellung werden in einer [separaten Anleitung](backup-restore.md) beschrieben.

## Sources

**Sources** importiert Inventar aus CSV, PostgreSQL, MySQL, SQLite oder NetBox. Der Bereich ist nur für `admin` verfügbar.

- **Connection** legt Typ und Verbindungsparameter fest;
- **Field mapping** ordnet CSV- oder SQL-Spalten zu; für NetBox ist die Zuordnung festgelegt;
- **Schedule** steuert die tägliche Synchronisierung und Richtlinien für neue, zurückkehrende und fehlende Geräte.

![Feldzuordnung der Inventarquelle](../images/source-device.png)

**Save** speichert die Quelle, ohne das importierte Inventar zu öffnen. **Preview** speichert und synchronisiert die Quelle und öffnet anschließend das Inventar. CSV- und SQLite-Pfade beziehen sich auf den NetConfig-Server, nicht auf den Computer des Administrators.

## Credentials

**Credentials** ist nur für `admin` verfügbar und enthält zwei Registerkarten:

- **Login groups** — wiederverwendbare Benutzernamen und Passwörter von Geräten;
- **Enable passwords** — geordnete Gruppen von Passwörtern für den privilegierten Modus.

![Formular für Gerätezugangsdaten](../images/credentials.png)

Die Gruppen-ID ist permanent; Anzeigename und Geheimnisse können geändert werden. Ein leeres Geheimnisfeld behält beim Bearbeiten den aktuellen Wert bei. Ein gespeichertes Passwort wird nicht erneut im Browser angezeigt.

## SSH jump host

**SSH jump host** konfiguriert einen SSH-Zwischenserver für Geräte, die vom NetConfig-Server nicht direkt erreichbar sind. Der Bereich ist nur für `admin` verfügbar.

Passwort und privater SSH-Schlüssel mit optionaler Passphrase werden unterstützt. **Test connection** verbindet sich nur mit dem Jump-Host und nicht mit dem Netzwerkgerät. Wählen Sie nach dem Erstellen des Servers **SSH via jump host** und diesen Server in der Zuweisungsregel. Die aktuelle Einschränkung der Hostschlüsselprüfung beschreibt [Sicherheit](security.md).

## Profiles

**Profiles** definiert Befehle, Ausgabedateien, Timeouts, Prompt-Muster, interaktive CLI und Enable-Modus. Der Bereich ist nur für `admin` verfügbar.

- **Commands per session**, **Delay between sessions** und **Maximum sessions** teilen eine lange Abfrage auf mehrere Verbindungen auf;
- **Replacements** maskiert veränderliche oder vertrauliche Werte;
- **Output post-processing** konfiguriert die optionale Ausgabeanalyse in eine Tabelle;
- **Test** prüft das bearbeitete Profil auf einem ausgewählten Gerät ohne Snapshots oder Git-Commits.

![Beispiel für ein Geräte-Abfrageprofil](../images/profile-mikrotik.png)

Änderungen gelten nach **Save** für neue Abfragen; vorhandene Snapshots bleiben unverändert. Weitere Informationen finden Sie unter [Abfrageprofile](getting-started/profiles.md).

## Assignment rules

**Assignment rules** verknüpft Inventareinträge mit Profil, Zugangsdatengruppe und geordneten Verbindungsmethoden. Der Bereich ist nur für `admin` verfügbar.

Eine Regel berücksichtigt Quelle, Hersteller und eine kommagetrennte Modelliste. Niedrigere Werte unter **Priority** werden zuerst geprüft; die erste Übereinstimmung gilt. **Add method** fügt eine Ersatzmethode hinzu, Pfeile ändern die Reihenfolge. Synchronisieren Sie nach einer Regeländerung die Quelle, um sie auf importierte Geräte anzuwenden.

![Zuweisungsregel und Verbindungsmethoden](../images/assignment-rule.png)

## Access

**Access** ist nur für `admin` verfügbar und enthält vier Registerkarten:

- **Accounts** — lokale Benutzer erstellen, Passwort, Rolle und Aktivstatus ändern sowie ausgewählte Einträge löschen;
- **LDAP** — Verzeichnisserver, Gruppen-Rollen-Zuordnungen, Prüfung und Synchronisierung;
- **RADIUS** — UDP-Server, Shared Secrets und Zuordnungen von `Class` oder `Filter-Id` zu Rollen;
- **Sign-in policy** — Reihenfolge von Local, LDAP und RADIUS, zulässige Methoden und separate TOTP-Anforderungen.

![Anmelderichtlinie und TOTP-Anforderungen](../images/sign-in-policy.png)

Lokale Passwörter müssen mindestens 12 Zeichen lang sein. Die ausführliche Konfiguration beschreibt [Sicherheit](security.md).

## Statistics

**Statistics** ist für alle Rollen verfügbar und aktualisiert sich automatisch alle 30 Sekunden. **Refresh** aktualisiert die Daten bei Bedarf. Wählbar sind **24 hours**, **7 days** oder **30 days**.

Karten zeigen die Anzahl der Geräte, erfolgreiche und problematische Zustände sowie Geräte ohne abgeschlossene Abfragen. Darunter finden sich Gesamtzahl der Läufe, Abfragen mit Änderungen, tägliche Entwicklung, Fehlerkategorien und problematische Geräte. Ein Klick auf ein problematisches Gerät öffnet seinen Verlauf.

![Statistik zu Geräten, Abfragen und Fehlern](../images/statistics.png)

## Abfragezeit und Zeitpunkt der Snapshot-Änderung

**Last poll** zeigt die letzte Abfrage. Eine Snapshot-Version gibt an, wann bestimmte Inhalte gespeichert wurden. Ist die Abfragezeit neuer, die Version aber unverändert, hat NetConfig das Gerät erfolgreich geprüft und keine Änderungen gefunden.

| Ergebnis | Bedeutung |
| --- | --- |
| **Not polled yet** | Für das Gerät gibt es noch keine abgeschlossene Abfrage. |
| **Data received** | Befehle wurden ausgeführt; der erfasste Inhalt ist unverändert. |
| **Data received, changes detected** | Befehle wurden ausgeführt und eine neue Konfigurationsversion gespeichert. |
| **Not all data received** | Einige Befehle sind fehlgeschlagen; prüfen Sie die einzelnen Befehlsergebnisse. |
| **Could not retrieve data** | Es wurde kein verwertbares Ergebnis erhalten; prüfen Sie Verbindungsversuche und Fehlerkategorie. |
| **Polling cancelled** | Der Lauf wurde abgebrochen; die gespeicherte Konfiguration wird durch dieses Ergebnis nicht ersetzt. |

Die vollständige Ersteinrichtung beschreibt [Erste Schritte](getting-started.md).
