# First sign-in and password change

## Signing in

Open `http://localhost:8080` on the Docker host or the HTTPS address provided by your administrator. Enter the username and password, then choose **Sign in**.

![NetConfig sign-in form](../../images/login.png)

A new Docker installation uses `admin/admin` by default. These credentials are created only with an empty database and do not reset an existing installation.

## Changing the initial password

Open **Access → Accounts** and select the `admin` row. Enter a unique password in **New password**, leave **Account active** enabled and choose **Save user**. The minimum password length is 12 characters.

![Changing the administrator password](../../images/change-password.png)

Sign in again with the new password. Do not use the device password or master key as the administrator password. User roles and external authentication are described in [Security](../security.md).

The initial setup requires four objects: device credentials, a polling profile, an inventory source and an assignment rule.
