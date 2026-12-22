# Abfrageprofile

Profile sind bearbeitbare Gerätetreiber. Sie werden über Formulare unter **Profiles** erstellt und geändert; aktive Versionen werden in der NetConfig-Datenbank gespeichert. Separate YAML-Dateien für die Gerätekonfiguration sind nicht erforderlich.

Ein Profil definiert Befehle, CLI-Prompts, Batch-Ausführung, Ersetzungen und optionale Tabellenanalyse. Änderungen gelten für neue Abfragen ohne Neustart von NetConfig. Profilversionen bleiben erhalten.

## Profil erstellen

Öffnen Sie **Profiles → New profile**. Geben Sie eine permanente Kennung unter **New profile ID** und einen verständlichen Namen unter **Name** ein. Die Kennung wird anschließend in Gerätezuweisungsregeln verwendet.

Jeder Befehl hat eine stabile Kennung, einen CLI-Befehl, einen Ausgabedateinamen, ein Timeout und ein Required-Kennzeichen. Der Fehler eines erforderlichen Befehls macht die Abfrage erfolglos. **Commands per session** teilt eine lange Befehlsliste auf mehrere Verbindungen auf; `0` führt alle Befehle über eine Verbindung aus. **Delay between sessions** und **Maximum sessions** schützen langsame Geräte.

Befehle unter **Initial session commands** werden nach der Anmeldung bei jeder Verbindung ausgeführt. Ihre Ausgabe wird nicht als Snapshot gespeichert. Auf Cisco-Geräten kann beispielsweise `terminal length 0` verwendet werden.

## Beispiel für ein MikroTik-RouterOS-Profil

Dieses Beispiel zeigt das Ausfüllen des Formulars für ein bestimmtes Gerät. Für andere Plattformen unterscheiden sich Befehle und Prompts.

Geben Sie `mikrotik-routeros` unter **New profile ID** und `MikroTik RouterOS` unter **Name** ein. Behalten Sie **Commands per session** bei `0`, damit alle Befehle über eine Verbindung ausgeführt werden. Geben Sie in der ersten Befehlszeile Folgendes ein:

- **ID**: `config`;
- **Command**: `export compact`;
- **File**: `config.txt`;
- **Timeout**: `60s`;
- **Required**: aktiviert.

![Formular für ein MikroTik-RouterOS-Profil](../../images/profile-mikrotik.png)

Aktivieren Sie **Interactive CLI**, damit NetConfig vor dem Senden des Befehls auf den RouterOS-Prompt wartet. Geben Sie unter **CLI prompt (regex)** Folgendes ein:

```text
\[[^\]\r\n]+@[^\]\r\n]+\] > $
```

Dieser Ausdruck erkennt Prompts wie `[netconfig@MikroTik] >`. Lassen Sie die initialen Sitzungsbefehle für dieses Beispiel leer. Prüfen Sie das Profil mit **Test** und wählen Sie danach **Save**.

## Interaktive CLI und Enable

Telnet verwendet den interaktiven Mechanismus. SSH führt Befehle einzeln aus, sofern kein interaktiver Prompt oder Enable konfiguriert ist; in diesen Fällen wird eine PTY-Shell geöffnet. **CLI prompt (regex)**, **Login prompt** und **Password prompt** verwenden Go-RE2-Regular Expressions. Das optionale Feld **Continue prompt after connection** definiert einen zusätzlichen Prompt, der vor der Befehlsausführung behandelt werden muss.

Aktivieren Sie für Geräte mit privilegiertem Modus **Enter privileged enable mode**, geben Sie den Übergangsbefehl wie `enable` ein und wählen Sie eine Gruppe unter **Enable password group**. Enable-Passwörter werden in verschlüsselten Zugangsdatengruppen gespeichert, nicht im Profil. Sie werden in der konfigurierten Reihenfolge ausprobiert.

## Ersetzungen

Regeln auf der Registerkarte **Replacements** maskieren Geheimnisse und entfernen veränderliche Werte vor Vergleich und Speicherung. Regeln werden von oben nach unten angewendet; Capture-Gruppen werden mit `${1}` eingefügt. Werte wie Uptime, Zähler und sich ändernde Zeitstempel dürfen keine falschen Konfigurationsänderungen erzeugen.

## Ausgabeanalyse

Die optionale Nachverarbeitung kann Zeilen filtern oder überspringen, Zeilen aus benannten Regex-Gruppen erzeugen, Ausgaben anhand von Trennzeichen aufteilen oder Spalten fester Breite lesen. Die letzte Operation muss eine Tabelle erzeugen. Die Rohausgabe bleibt auch bei einem Analysefehler erhalten. Parserfehler haben eine eigene Ergebniskategorie.

Verwenden Sie **Test**, um ein Gerät auszuwählen und das Profil zu prüfen, ohne operative Läufe, Snapshots oder Git-Commits zu erzeugen. Prüfen Sie jeden Befehl und jede Sitzung, bevor Sie das Profil vielen Geräten zuweisen.
