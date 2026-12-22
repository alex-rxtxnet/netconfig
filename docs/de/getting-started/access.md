# Erste Anmeldung und Passwortänderung

## Anmelden

Öffnen Sie `http://localhost:8080` auf dem Docker-Host oder die vom Administrator bereitgestellte HTTPS-Adresse. Geben Sie Benutzername und Passwort ein und wählen Sie **Sign in**.

![NetConfig-Anmeldeformular](../../images/login.png)

Eine neue Docker-Installation verwendet standardmäßig `admin/admin`. Diese Zugangsdaten werden nur bei einer leeren Datenbank erstellt und setzen eine vorhandene Installation nicht zurück.

## Initiales Passwort ändern

Öffnen Sie **Access → Accounts** und wählen Sie die Zeile `admin`. Geben Sie unter **New password** ein eindeutiges Passwort ein, lassen Sie **Account active** aktiviert und wählen Sie **Save user**. Die Mindestlänge beträgt 12 Zeichen.

![Administratorpasswort ändern](../../images/change-password.png)

Melden Sie sich mit dem neuen Passwort erneut an. Verwenden Sie weder das Gerätepasswort noch den Hauptschlüssel als Administratorpasswort. Benutzerrollen und externe Authentifizierung beschreibt [Sicherheit](../security.md).

Für die Ersteinrichtung werden vier Objekte benötigt: Gerätezugangsdaten, ein Abfrageprofil, eine Inventarquelle und eine Zuweisungsregel.
