# Seguridad

## Llave maestra

NetConfig cifra contraseñas de dispositivos, tokens y otros secretos guardados con AES-256-GCM.La clave maestra de 32 bytes está representada por 64 caracteres hexadecimales.Mantenga una copia protegida independiente: las copias de seguridad no contienen la clave maestra y los secretos cifrados no se pueden recuperar sin ella.

Hay dos modos de inicio disponibles:

- `file` lee una clave existente de `MASTER_KEY_FILE`, un secreto de contenedor o una credencial systemd y se inicia automáticamente.Este es el modo predeterminado.
- `manual` deja el servicio bloqueado después de cada reinicio hasta que un administrador ingresa la clave en el formulario de interfaz de usuario web inicial.Desbloquear secretos no reemplaza la autenticación del usuario.

Seleccione el siguiente modo en **Configuración → Seguridad**.Es necesario reiniciar.La clave actual nunca se muestra.Para cambiar del modo manual al modo de archivo, proporcione el archivo que contiene la misma clave;NetConfig verifica una verificación de clave almacenada antes de aceptar la configuración.

Para systemd, establezca el propietario `root:root` y los permisos `0600` en el archivo de clave.Para el montaje bind de Docker Compose, use permisos `0444` para que el contenedor sin privilegios pueda leerlo.No confirme la clave en Git.Un proxy inverso con HTTPS es responsabilidad de implementación del administrador y se recomienda encarecidamente antes de ingresar credenciales o una clave maestra.

## Usuarios y roles

Las contraseñas locales se codifican con Argon2id.Las sesiones son del lado del servidor, caducan después de 12 horas y utilizan cookies `HttpOnly` y `SameSite=Strict`.Habilite las cookies seguras cuando utilice HTTPS.

Los roles son `viewer` para acceso de lectura, `operator` para acceso de lectura y sondeo manual, y `admin` para configuración, inventario y administración de usuarios.Los servidores LDAP y RADIUS pueden participar en una cadena de autenticación ordenada.Las asignaciones de grupos o atributos asignan roles;El TOTP opcional se configura por método.

## Conexiones de dispositivos

Prefiere SSH con claves de host verificadas.Telnet, comprobaciones inseguras de claves de host, HTTP y verificación TLS deshabilitada están destinados únicamente a entornos de prueba aislados.La verificación del host de salto se configura por separado de la verificación del dispositivo de destino.

Los registros de auditoría registran los inicios de sesión, los cambios de configuración y la actividad de sondeo sin almacenar contraseñas ni tokens.Consulte [Copia de seguridad y restauración] (backup-restore.md) para conocer los requisitos clave durante la recuperación.
