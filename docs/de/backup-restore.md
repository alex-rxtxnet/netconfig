# Sichern und Wiederherstellen

NetConfig verfügt über zwei unabhängige Speicherkomponenten:

- SQLite enthält Inventar-, Benutzer-, Einstellungs- und Abfragestatistiken.
- Git enthält Snapshot-Dateien und einen Konfigurationsänderungsverlauf.

Laden Sie beide unter **Einstellungen → Speicher** herunter.Archive werden in einem temporären Verzeichnis erstellt und nicht auf dem Server gespeichert.Es gibt keinen automatischen Backup-Zeitplan oder eine automatische Backup-Rotation.SQLite-Archive enthalten vertrauliche Daten;Bewahren Sie sie sicher auf.Keines der Archive enthält den Hauptschlüssel.

## Konsistente Sicherung

Laden Sie für den Routinebetrieb SQLite- und Git-Archive dicht nebeneinander herunter und notieren Sie die Release-Version.Bewahren Sie den Original-Hauptschlüssel an einem separaten, geschützten Ort auf.Remote Git ist kein Ersatz für das SQLite-Backup.

## Wiederherstellen

Bei der Wiederherstellung wird nur die ausgewählte Komponente ersetzt und keine Sicherheitskopie erstellt.Laden Sie zunächst aktuelle Backups herunter.

1. Stoppen Sie die aktive Arbeit und wählen Sie den passenden Archivtyp aus.
2. Stellen Sie SQLite oder Git über das Speicherfenster wieder her.
3. Warten Sie, bis der Dienst neu gestartet wird, und entsperren Sie ihn mit dem Originalschlüssel, wenn der manuelle Modus aktiv ist.
4. Überprüfen Sie den Konsistenzbericht auf Geräte-IDs, die nur in SQLite oder nur in Git vorhanden sind.
5. Überprüfen Sie Benutzer, Einstellungen, letzte Ausführungen, Snapshot-Vorschauen und eine manuelle Geräteabfrage.

Ein falscher Schlüssel wird durch die gespeicherte Schlüsselprüfung abgelehnt.Bei Verlust des Schlüssels können vorhandene verschlüsselte Geheimnisse nicht entschlüsselt werden;Durch das Wiederherstellen von Konfigurationsdateien allein werden diese nicht wiederhergestellt.

## Vor Upgrades

Sichern Sie beide Komponenten, bewahren Sie Volumes auf und zeichnen Sie Image-Tags auf.Testen Sie die Wiederherstellung in einer isolierten Umgebung, bevor Sie sich darauf verlassen.Löschen Sie die vorherige Installation nicht, bis Zustand, Authentifizierung, Verlauf und Abfragen überprüft wurden.Siehe [Installation](installation.md) und [Sicherheit](security.md).
