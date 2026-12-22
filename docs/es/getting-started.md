# Primeros pasos

Esta secuencia le guía desde una instalación vacía de NetConfig hasta la primera instantánea de configuración. El ejemplo utiliza un dispositivo MikroTik RouterOS de laboratorio y un inventario CSV. Las etiquetas de la interfaz web permanecen en inglés porque las capturas muestran la interfaz inglesa.

Complete primero la [instalación](installation.md). Utilice una cuenta de administrador y un dispositivo de prueba aislado, no equipos de producción.

## Orden de configuración

1. [Primer inicio de sesión y cambio de contraseña](getting-started/access.md) — inicie sesión y cambie la contraseña inicial del administrador.
2. [Credenciales del dispositivo](getting-started/device-profile.md) — cree un grupo con el nombre de usuario y la contraseña del dispositivo.
3. [Perfiles de sondeo](getting-started/profiles.md) — defina comandos, indicadores CLI y otros parámetros de conexión con el dispositivo.
4. [Fuente de inventario y regla de asignación](getting-started/inventory.md) — importe un dispositivo desde CSV y vincúlelo con un perfil y credenciales.
5. [Sondeo e historial de cambios](getting-started/polling.md) — ejecute el primer sondeo y compruebe un resultado sin cambios, un diff y los detalles de ejecución.

Siga las páginas en orden: cada una utiliza objetos creados anteriormente. Al terminar, continúe con la [referencia de la interfaz](interface.md), [Configuración](configuration.md) y [Seguridad](security.md).
