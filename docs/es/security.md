# Seguridad

## Clave maestra

NetConfig cifra contraseñas de dispositivos, tokens y otros secretos guardados con AES-256-GCM. La clave maestra tiene 32 bytes y se escribe como 64 caracteres hexadecimales. Conserve una copia independiente y protegida: los archivos de copia de seguridad no la contienen y, sin ella, los secretos cifrados no se pueden recuperar.

Hay dos modos de inicio disponibles:

- `file` — el modo predeterminado. NetConfig lee una clave existente de `MASTER_KEY_FILE`, un secreto de contenedor o una credencial de systemd y se inicia automáticamente.
- `manual` — después de cada reinicio, el servicio permanece bloqueado hasta que un administrador introduce la clave en el formulario independiente **Unlock secret storage**. Después del desbloqueo sigue siendo necesario iniciar sesión como usuario.

El modo se selecciona en **Settings → Security** y se aplica después de reiniciar. La clave actual nunca se muestra y esta configuración no la cambia. Para pasar del modo manual al modo de archivo, indique la ruta absoluta a un archivo con la misma clave: NetConfig la comprueba antes de guardar.

![Selección del origen de la clave maestra](../images/settings-security.png)

Para systemd, establezca el propietario `root:root` y los permisos `0600` en el archivo de clave. Para un montaje bind de Docker Compose, utilice `0444` para que el contenedor sin privilegios pueda leer la clave. No añada la clave a Git ni la guarde únicamente dentro de una copia de seguridad de la base de datos.

## HTTPS y sesiones

Para utilizar HTTPS, dirija un proxy inverso al puerto HTTP `8080` de NetConfig. No es necesario configurar TLS dentro de la aplicación.

El proxy inverso debe enviar el encabezado estándar `X-Forwarded-Proto`. Cuando su valor es `https`, NetConfig establece automáticamente el indicador `Secure` en la cookie de sesión; con HTTP directo no se establece para que el inicio de sesión siga funcionando en un entorno aislado.

Las sesiones se almacenan en el servidor, caducan después de 12 horas y utilizan cookies `HttpOnly` y `SameSite=Strict`. Cerrar sesión termina la sesión del servidor.

## Usuarios y roles locales

Las contraseñas locales se cifran mediante hash con Argon2id; la longitud mínima de una contraseña nueva es de 12 caracteres. En **Access → Accounts**, un administrador puede crear usuarios, cambiar su rol y contraseña, desactivar cuentas o eliminar usuarios seleccionados. El nombre de un usuario existente no se puede editar. Un campo **New password** vacío conserva la contraseña anterior.

![Edición de un usuario local](../images/change-password.png)

Roles disponibles:

- `viewer` — dispositivos, historial, instantáneas, búsqueda, registros y estadísticas;
- `operator` — funciones de `viewer` y sondeo manual mediante **Poll now**;
- `admin` — todas las acciones operativas y de administración.

NetConfig impide eliminar o desactivar al último administrador activo, así como quitarle su rol. Antes de cambiar su propia cuenta, asegúrese de que quede otro administrador operativo.

## LDAP

Abra **Access → LDAP → Add** y complete:

- **Name** y **Priority** — nombre del servidor y orden de comprobación; las prioridades menores se comprueban antes;
- **URL** — `ldaps://server:636` para una conexión protegida o `ldap://server:389` solo en un entorno de confianza;
- **Base DN** — raíz de la búsqueda de usuarios;
- **Bind DN** y **Bind DN password** — cuenta de servicio para la búsqueda; un Bind DN vacío permite acceso anónimo;
- **User filter** y **Username attribute** — filtro de registros y atributo del nombre de inicio de sesión;
- **Groups and roles** — DN completo del grupo, signo `=` y rol `admin`, `operator` o `viewer`, una asignación por línea;
- **Default role** — rol utilizado si ninguna asignación de grupos coincide;
- **Synchronization interval, sec.** — periodo de actualización de las cuentas locales; `0` desactiva la sincronización automática;
- **Server participates in authentication chain** — activa el servidor sin eliminar su configuración.

Ejemplo de asignaciones de grupos:

```text
cn=netconfig-admins,ou=groups,dc=example,dc=local=admin
cn=netconfig-viewers,ou=groups,dc=example,dc=local=viewer
```

![Conexión LDAP y asignación de grupos a roles](../images/access-ldap.png)

**Test connection** comprueba los parámetros introducidos en el formulario y muestra el número de usuarios encontrados. **Save server** guarda el servidor. **Synchronize now** actualiza las cuentas locales a partir de los servidores LDAP guardados. Una contraseña Bind DN vacía durante la edición conserva el secreto anterior. No active **Do not verify TLS certificate** en una red de producción.

## RADIUS

En **Access → RADIUS → Add**, indique el nombre, la dirección UDP y el puerto del servidor, normalmente `1812`, el shared secret, la prioridad, el tiempo de espera y el rol predeterminado. RADIUS utiliza UDP y no sustituye un transporte protegido: no transmita tráfico de autenticación a través de una red que no sea de confianza.

Para asignar roles, el servidor debe devolver el atributo `Class` o `Filter-Id` en una respuesta `Access-Accept`. En **Class / Filter-Id → role**, indique el valor del atributo y el rol separados por `=`, una asignación por línea:

```text
netconfig-admin=admin
netconfig-viewer=viewer
```

![Conexión RADIUS y asignación de atributos a roles](../images/access-radius.png)

Después de guardar, utilice **Test credentials**: la comprobación envía las credenciales de prueba indicadas al servidor RADIUS guardado y no modifica la cuenta local. Un shared secret vacío durante la edición conserva el valor anterior.

## Orden de inicio de sesión y TOTP

En **Access → Sign-in policy**, active los métodos permitidos **Local**, **LDAP** y **RADIUS**, establezca su orden de comprobación y seleccione **Save policy**. El primer método correcto completa la autenticación. Las prioridades independientes de los servidores LDAP y RADIUS se aplican dentro de su método correspondiente.

![Orden de los métodos de inicio de sesión y requisitos de TOTP](../images/sign-in-policy.png)

**Require TOTP** se puede activar de forma independiente para cada método. En el primer inicio de sesión, el usuario escanea un código QR en una aplicación de autenticación y confirma un código de seis dígitos; posteriormente solo necesita el código actual. No desactive el inicio de sesión local hasta comprobar el método externo y una cuenta de administrador de reserva.

## Conexiones con dispositivos y Git

Prefiera SSH en lugar de Telnet: Telnet transmite credenciales y resultados de comandos sin cifrado. HTTP para NetBox o Git remoto y la desactivación de la comprobación TLS están destinados únicamente a entornos aislados.

**Importante:** en la interfaz web actual, los dispositivos de destino y los hosts de salto SSH solo admiten el modo `insecure` sin comprobación de la clave de host SSH. SSH cifra la conexión, pero no protege contra la suplantación del dispositivo. Utilice estas conexiones solo en una red de confianza o un entorno aislado; no describa este modo como autenticación del dispositivo.

## Registros y copias de seguridad

**Logs** registra inicios de sesión, cambios administrativos, sincronizaciones y sondeos sin almacenar contraseñas ni tokens. Todos los roles pueden consultar los registros. Los errores de una conexión concreta se analizan mejor en los detalles de ejecución del dispositivo.

![Registro de eventos de la aplicación y de auditoría](../images/logs.png)

Los archivos SQLite contienen datos confidenciales y secretos cifrados, pero no la clave maestra. Los requisitos de la clave durante la recuperación se describen en [Copia de seguridad y restauración](backup-restore.md).
