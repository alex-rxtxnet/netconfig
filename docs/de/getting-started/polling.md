# Abfrage und Änderungsverlauf

## Synchronisierung und Abfrage

Öffnen Sie nach der Synchronisierung **Devices** und wählen Sie das importierte Gerät. Prüfen Sie zugewiesenes Profil, Zugangsdatengruppe und Verbindungsmethode und wählen Sie **Poll now**.

![Gerät bereit zur manuellen Abfrage](../../images/manual-poll.png)

Warten Sie auf das Ende des Laufs. Die erste erfolgreiche Abfrage speichert die Befehlsausgabe und erstellt den Konfigurationsverlauf. Öffnen Sie bei einem Fehler die Lauf-Details, statt dieselbe Abfrage wiederholt zu starten.

## Ergebnis ohne Änderungen

Wählen Sie erneut **Poll now**, ohne etwas am Gerät zu ändern. **Data received** bedeutet, dass die neue Abfrage erfolgreich abgeschlossen wurde, die Konfiguration jedoch der vorherigen entsprach und daher kein neuer Git-Commit erforderlich war.

![Erfolgreiche Abfrage ohne Konfigurationsänderung](../../images/poll-unchanged.png)

Die Zeit der letzten Abfrage wird aktualisiert, während die Konfigurationsversion gleich bleibt. Dies ist normaler Betrieb und keine eingefrorene Seite.

## Kontrollierte Änderung

Fügen Sie ausschließlich auf dem Laborgerät einen harmlosen Kommentar hinzu oder ändern Sie ihn. Wiederholen Sie die Abfrage. **Data received, changes detected** bedeutet, dass NetConfig die Ausgabe erhalten und eine neue Version gespeichert hat.

Führen Sie diesen Schritt auf Produktivgeräten nicht ohne genehmigte Änderung und Rollback-Plan durch.

## Verlauf und Versionsvergleich

Wählen Sie das Gerät und öffnen Sie seinen Abfrageverlauf. Wählen Sie die beiden zu vergleichenden Versionen. Der Diff sollte nur Ihren Kommentar und normale Änderungen der geräteseitigen Betriebsausgabe enthalten.

![Vergleich der Konfigurationsversionen](../../images/configuration-diff.png)

Der Zeitstempel des Snapshots zeigt, wann diese Version erfasst wurde. Er hat eine andere Bedeutung als der Zeitpunkt der letzten erfolgreichen Abfrage.

## Lauf-Details

Öffnen Sie einen Lauf, um Verbindungsversuche, den gewählten Transport und Port, einzelne Befehlsergebnisse, Sitzungen, Timeouts und Fehler zu sehen. SSH-Authentifizierungsfehler, ein nicht erreichbarer Host und ein Befehlsfehler sind unterschiedliche Situationen und erfordern unterschiedliche Maßnahmen.

![Details eines Abfragelaufs](../../images/run-details.png)

## Einstellungen und nächste Schritte

Konfigurieren Sie unter **Settings** Parallelität, Verbindungs- und Lauf-Timeouts, Wiederholungen und den optionalen täglichen Zeitplan. Zeitpläne für die Quellsynchronisierung werden separat unter **Sources** konfiguriert.

![Abfrageparameter, Zeitplan und Sprache der Oberfläche](../../images/settings-execution.png)
