# Configuración

Los parámetros operativos se configuran mediante la interfaz web con una cuenta `admin`. Los secretos de dispositivos, fuentes de inventario y autenticación externa se almacenan cifrados y no se devuelven al navegador. La configuración ilustrada del primer dispositivo se describe en [Primeros pasos](getting-started.md).

Las etiquetas siguientes corresponden a la interfaz inglesa mostrada en las capturas.

## Fuentes de inventario

Abra **Sources → Add source** y seleccione uno de los tipos:

- **CSV file** — un archivo delimitado en el servidor o dentro del contenedor de NetConfig;
- **PostgreSQL**, **MySQL** o **SQLite** — inventario procedente de una base de datos;
- **NetBox** — dispositivos obtenidos mediante la API de NetBox.

Las rutas CSV o SQLite se refieren al servidor NetConfig, no al equipo del administrador. El contenedor debe poder leer el archivo; si es necesario, añada el montaje de solo lectura correspondiente en Docker Compose. Las fuentes SQL aceptan una consulta `SELECT` o `WITH` de solo lectura. Utilice una cuenta de base de datos independiente con los privilegios mínimos necesarios.

Para NetBox, indique la URL base sin la ruta de la API y un token con permiso de lectura de dispositivos. La asignación de campos de NetBox es fija: ID, nombre, IP primaria, fabricante y modelo. Utilice HTTPS fuera de un laboratorio aislado; **Allow HTTP in the lab** transmite el token sin cifrado.

En la pestaña **Field mapping** para CSV y SQL, asigne los nombres de las columnas a **External ID**, **Device name**, **IP address**, **Vendor** y **Model**. El ID externo debe ser estable y único dentro de la fuente.

![Asignación de campos de la fuente de inventario](../images/source-device.png)

En la pestaña **Schedule** se configura:

- **Automatic synchronization**, junto con la hora y la zona horaria de la sincronización diaria;
- **Enable new devices** y **Enable returning devices** — activa automáticamente el sondeo de dispositivos nuevos y que regresan;
- **If a device disappears** — desactiva su sondeo o solo lo marca como ausente;
- **Source active** — excluye temporalmente la fuente de la sincronización sin eliminar su configuración.

**Save** guarda la fuente. **Preview** la guarda, inicia la sincronización y abre el inventario importado. Cada fuente administra únicamente sus propios registros. Si la sincronización falla o devuelve datos incompletos, el inventario activo no se sustituye. Desactivar el sondeo conserva el historial de configuraciones.

## Credenciales

En **Credentials → Login groups**, cree un grupo con un **Group ID** permanente, un **Display name** descriptivo y el nombre de usuario y la contraseña del dispositivo. El ID no se puede cambiar después de crearlo. Un campo de contraseña vacío durante la edición conserva el valor anterior.

![Formulario del grupo de credenciales del dispositivo](../images/credentials.png)

Si los comandos requieren modo privilegiado, abra **Credentials → Enable passwords** y cree un grupo ordenado de contraseñas. Se prueban de arriba abajo hasta la primera correcta. El grupo de contraseñas enable se selecciona en el perfil de sondeo, no en la regla de asignación.

## Reglas de asignación

Abra **Assignment rules → Add** y configure:

- **Scope**, **Vendor from source** y **Comma-separated models** — condiciones de coincidencia;
- **Polling command profile** — comandos y procesamiento de resultados;
- **Credential group** — credenciales de conexión;
- **Connection methods** — lista ordenada de SSH, Telnet o SSH via jump host con puertos;
- **Priority** — los valores menores se comprueban primero y se aplica la primera regla coincidente.

![Regla de asignación y métodos de conexión](../images/assignment-rule.png)

Los métodos de conexión se prueban de arriba abajo hasta el primero correcto. Para **SSH via jump host**, cree primero un servidor en **SSH jump host**. Después de cambiar una regla, sincronice de nuevo la fuente: guardar el formulario por sí solo no vuelve a calcular las asignaciones existentes.

El inventario es de solo lectura. Las asignaciones de dispositivos se cambian mediante reglas y sincronización, no editando la fila del dispositivo.

## Parámetros de sondeo

En **Settings → Execution**, configure:

- **Concurrent devices** — de 1 a 100 dispositivos simultáneos;
- **Connection, seconds** — de 1 a 300 segundos por método de conexión;
- **Entire run, seconds** — de 30 a 3600 segundos para toda la ejecución, incluidas las reconexiones por lotes;
- **Retry attempts** — de 0 a 5 reintentos tras una ejecución fallida; cero significa un intento.

Un dispositivo no puede ser sondeado por dos ejecuciones simultáneamente. Un perfil puede dividir una lista larga de comandos entre varias sesiones.

**Settings → Global polling schedule** sondea todos los dispositivos activos diariamente a la hora y zona horaria indicadas. No sincroniza las fuentes: sus programaciones se configuran por separado en **Sources**. El sondeo manual sigue disponible con la programación activada.

![Parámetros de ejecución, idioma y programación de sondeo](../images/settings-execution.png)

## Almacenamiento y Git remoto

SQLite almacena inventario, usuarios, ajustes y estadísticas de ejecuciones. El directorio Git almacena instantáneas sin procesar y procesadas con historial de versiones.

En **Settings → Storage** puede cambiar las rutas de SQLite y Git. Los archivos existentes no se mueven automáticamente. Después de guardar, seleccione **Restart and apply** y confirme el reinicio; los sondeos activos se interrumpirán. Hasta el reinicio se utilizan las rutas anteriores.

Si **Push new snapshots to remote Git** está activado, el envío se realiza después de cada nuevo commit local. Un error de envío remoto no elimina la instantánea local. Indique una URL sin credenciales, una rama y un método de autenticación: clave privada SSH, contraseña SSH o nombre de usuario HTTP y token/contraseña. **Check connection** comprueba el acceso y **Push now** envía el historial local cuando se solicita.

![Almacenamiento y envío de instantáneas a Git remoto](../images/settings-storage.png)

## Idioma de la interfaz

En **Settings → Interface language** están disponibles inglés, ruso, alemán, español y chino simplificado. El idioma seleccionado se aplica inmediatamente después de guardar y es común para todos los usuarios.

Consulte también [Seguridad](security.md), [Perfiles de sondeo](getting-started/profiles.md) y [Copia de seguridad y restauración](backup-restore.md).
