# Primer inicio de sesión y cambio de contraseña

## Inicio de sesión

Abra `http://localhost:8080` en el host Docker o la dirección HTTPS proporcionada por su administrador. Introduzca el nombre de usuario y la contraseña y seleccione **Sign in**.

![Formulario de inicio de sesión de NetConfig](../../images/login.png)

Una instalación Docker nueva utiliza `admin/admin` de forma predeterminada. Estas credenciales solo se crean con una base de datos vacía y no restablecen una instalación existente.

## Cambio de la contraseña inicial

Abra **Access → Accounts** y seleccione la fila `admin`. Introduzca una contraseña única en **New password**, deje **Account active** activado y seleccione **Save user**. La longitud mínima de la contraseña es de 12 caracteres.

![Cambio de la contraseña del administrador](../../images/change-password.png)

Vuelva a iniciar sesión con la nueva contraseña. No utilice la contraseña del dispositivo ni la clave maestra como contraseña del administrador. Los roles de usuario y la autenticación externa se describen en [Seguridad](../security.md).

La configuración inicial requiere cuatro objetos: credenciales del dispositivo, un perfil de sondeo, una fuente de inventario y una regla de asignación.
