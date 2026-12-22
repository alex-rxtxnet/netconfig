# Inventarquelle und Zuweisungsregel

## Inventarquelle hinzufügen

Erstellen Sie eine CSV-Datei auf dem NetConfig-Server oder in seinem Container. Beispiel:

```csv
external_id,hostname,address,vendor,model
chr-lab,Lab MikroTik CHR,192.0.2.10,MikroTik,CHR
```

Die Adresse `192.0.2.10` dient nur der Dokumentation. Ersetzen Sie sie durch die Adresse Ihres Testgeräts. NetConfig muss die Datei lesen können.

Öffnen Sie **Sources → Add source**. Geben Sie `lab-inventory` unter **ID**, `Lab inventory` unter **Name** ein, wählen Sie **CSV file** unter **Type** und geben Sie den serverseitigen Dateipfad an. Ordnen Sie unter **Field mapping** die Felder **External ID**, **Device name**, **IP address**, **Vendor** und **Model** den CSV-Spaltennamen zu.

![Feldzuordnung der CSV-Quelle](../../images/source-device.png)

Lassen Sie unter **Schedule** die Optionen **Enable new devices** und **Enable returning devices** aktiviert. Wählen Sie **Save** und danach **Preview**. Die Vorschau speichert und synchronisiert die Quelle und öffnet das importierte Inventar. Beheben Sie gemeldete Spalten- oder Berechtigungsfehler, bevor Sie fortfahren.

## Zuweisungsregel hinzufügen

Öffnen Sie **Assignment rules → Add** und füllen Sie die Felder aus:

- **Rule ID**: `lab-mikrotik`;
- **Scope**: `Lab inventory`;
- **Vendor from source**: `MikroTik`;
- **Comma-separated models**: leer lassen für jedes Modell oder `CHR` eingeben;
- **Polling command profile**: `mikrotik-routeros`;
- **Credential group**: `Lab devices`.

Behalten Sie **SSH** und Port `22` unter **Connection methods** bei. Speichern Sie die Regel und synchronisieren Sie die Quelle erneut, damit die Zuweisung angewendet wird.

![Verbindungsregel für MikroTik über SSH](../../images/assignment-rule.png)

Regeln mit niedrigeren Prioritätswerten werden zuerst geprüft. Die erste passende Regel gilt. Wählen Sie **SSH via jump host** erst nach der Konfiguration eines Zwischenservers.

In der aktuellen Weboberfläche werden SSH-Verbindungen ohne Prüfung des Hostschlüssels erstellt. Für den hier beschriebenen isolierten Stand ist dies zulässig, bestätigt aber nicht die Echtheit des Geräts. Einschränkungen und Empfehlungen beschreibt [Sicherheit](../security.md).
