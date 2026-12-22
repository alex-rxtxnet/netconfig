# Sichern und Wiederherstellen

NetConfig verwendet zwei unabhängige Speicher:

- SQLite — Inventar, Benutzer, Einstellungen und Abfragestatistiken;
- Git — Snapshot-Dateien und Verlauf der Konfigurationsänderungen.

Wählen Sie unter **Settings → Storage** die Optionen **Download SQLite backup** und **Download Git backup**. Der Browser lädt zwei unabhängige Archive herunter. Sie werden in einem temporären Verzeichnis erstellt und nicht auf dem Server aufbewahrt. Es gibt weder einen automatischen Sicherungszeitplan noch eine Rotation.

![Archive herunterladen und SQLite und Git wiederherstellen](../images/settings-backup.png)

Das SQLite-Archiv enthält vertrauliche Daten und verschlüsselte Geheimnisse und muss geschützt aufbewahrt werden. Kein Archiv enthält den Hauptschlüssel: Bewahren Sie ihn separat auf.

## Konsistente Sicherung

Laden Sie für regelmäßige Sicherungen die SQLite- und Git-Archive mit möglichst geringem zeitlichen Abstand herunter und notieren Sie die NetConfig-Version. Bewahren Sie den ursprünglichen Hauptschlüssel separat und geschützt auf. Remote-Git ersetzt keine SQLite-Sicherung.

## Wiederherstellung

Die Wiederherstellung ersetzt nur die ausgewählte Komponente und erstellt nicht automatisch eine Schutzkopie. Laden Sie zuerst die aktuellen Archive herunter. Die maximale Größe eines hochgeladenen Archivs beträgt 512 MiB; sein Typ muss zum ausgewählten Speicher passen.

1. Beenden Sie aktive Arbeiten und warten Sie auf das Ende laufender Abfragen.
2. Wählen Sie unter **Configuration and statistics (SQLite)** oder **Snapshot history (Git)** die Option **Choose archive** und die entsprechende Datei.
3. Bestätigen Sie den Austausch mit **Restore SQLite** oder **Restore Git**. NetConfig prüft das Archiv sowie die Integrität von SQLite oder des Git-Repositorys, ersetzt den ausgewählten Speicher und startet den Dienst neu.
4. Warten Sie, bis der Dienst verfügbar ist, und melden Sie sich erneut an. Ist der manuelle Modus aktiv, entsperren Sie den Speicher zuerst mit dem ursprünglichen Schlüssel.
5. Prüfen Sie den Bericht **SQLite and Git consistency after restore**: Er listet Geräte-IDs, die nur in SQLite oder nur in Git vorhanden sind. Abweichungen werden nicht automatisch korrigiert.
6. Prüfen Sie Benutzer, Einstellungen, letzte Läufe, Snapshot-Anzeige und manuelle Abfrage.

Die Wiederherstellung selbst prüft nicht, ob das SQLite-Archiv zum aktuellen Hauptschlüssel gehört. Beim Start prüft NetConfig den Installationsschlüssel; ein falscher Schlüssel kann die Geheimnisse nicht entsperren. Testen Sie auch nach einem erfolgreichen Start die Verbindung zu einem Gerät und zu externen Diensten. Ist der Schlüssel verloren, können vorhandene verschlüsselte Geheimnisse nicht entschlüsselt werden; das Wiederherstellen von Konfigurationsdateien allein stellt sie nicht wieder her.

## Vor Upgrades

Sichern Sie beide Komponenten, bewahren Sie die Volumes auf und notieren Sie die Image-Tags. Testen Sie die Wiederherstellung in einer isolierten Umgebung, bevor Sie sich darauf verlassen. Löschen Sie die vorherige Installation erst, nachdem Betrieb, Authentifizierung, Verlauf und Abfrage überprüft wurden.

Siehe [Installation](installation.md) und [Sicherheit](security.md).
