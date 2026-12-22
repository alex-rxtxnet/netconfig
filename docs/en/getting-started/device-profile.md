# Device credentials

## Adding credentials

Open **Credentials → Add** and complete:

- **Group ID** — a permanent identifier such as `lab-devices`; it cannot be changed after creation;
- **Display name** — a readable name such as `Lab devices`;
- **Device username** and **Device password** — an account allowed to run the profile commands on the device.

![Credential group form before entering a password](../../images/credentials.png)

Choose **Save**. The password is stored encrypted and is never returned to the browser. The password field is intentionally empty in the screenshot.

Before adding an inventory source, create an appropriate profile using the separate [Polling profiles](profiles.md) guide. It describes commands, CLI prompts, batched sessions, enable, replacements and profile testing.
