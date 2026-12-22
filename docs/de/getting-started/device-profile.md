# Gerätezugangsdaten

## Zugangsdaten hinzufügen

Öffnen Sie **Credentials → Add** und füllen Sie die Felder aus:

- **Group ID** — eine permanente Kennung wie `lab-devices`; sie kann nach dem Erstellen nicht geändert werden;
- **Display name** — ein verständlicher Name wie `Lab devices`;
- **Device username** und **Device password** — ein Konto, das die Profilbefehle auf dem Gerät ausführen darf.

![Formular für Zugangsdaten vor der Passworteingabe](../../images/credentials.png)

Wählen Sie **Save**. Das Passwort wird verschlüsselt gespeichert und nicht erneut an den Browser zurückgegeben. Das Passwortfeld ist auf dem Bild absichtlich leer.

Erstellen Sie vor dem Hinzufügen einer Inventarquelle ein passendes Profil gemäß der separaten Anleitung [Abfrageprofile](profiles.md). Sie beschreibt Befehle, CLI-Prompts, Batch-Sitzungen, Enable, Ersetzungen und die Profilprüfung.
