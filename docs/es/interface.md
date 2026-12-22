# Referencia de la interfaz

La navegación izquierda separa las operaciones diarias de la administración. A continuación se utilizan los roles `viewer`, `operator` y `admin`. Los nombres de secciones y botones corresponden a la interfaz inglesa mostrada en las capturas. El acceso de lectura nunca revela los secretos guardados de los dispositivos.

## Devices

**Devices** muestra dispositivos activos, direcciones, fabricantes, modelos, perfiles asignados y hora y resultado del último sondeo. El campo de búsqueda filtra el inventario por nombre, ID o dirección. Los encabezados de columna cambian la ordenación y el panel inferior controla la paginación.

Seleccione un dispositivo para abrir una pestaña independiente con su historial. Ofrece sondeo manual, intentos de conexión, resultados de comandos, instantáneas guardadas y comparación de versiones. Varios dispositivos abiertos permanecen en pestañas junto a **Devices**.

![Dispositivo e historial de sondeos](../images/netconfig-overview.png)

- `viewer`: consultar dispositivos, historial, instantáneas y comparaciones;
- `operator`: además, iniciar una ejecución mediante **Poll now**;
- `admin`: las mismas acciones operativas; las asignaciones se cambian mediante reglas.

En los detalles de ejecución, **Device connection** muestra los métodos probados, el puerto, la etapa y el error. **Command results** muestra el estado de cada comando y el número de sesión. **Snapshot and diff** abre las versiones guardadas de un comando concreto.

## Search

**Search** busca texto en configuraciones ya recopiladas y no se conecta a los dispositivos. Hay dos modos disponibles:

- **Current snapshots** — las últimas instantáneas guardadas;
- **History** — versiones de Git con límites opcionales de periodo **From** y **To**.

Introduzca **Search text**, seleccione opcionalmente un dispositivo y **Command / file** y pulse **Search**. El resultado muestra dispositivo, archivo, línea, fragmento y fecha de la versión. Seleccione una fila para abrir la instantánea en la línea encontrada. **Previous** y **Next** permiten recorrer los resultados; una advertencia de resultado incompleto significa que debe restringir los filtros.

Todos los roles pueden buscar y abrir los resultados disponibles.

![Búsqueda en instantáneas actuales e historial de Git](../images/search.png)

## Logs

**Logs** muestra eventos de la aplicación y de auditoría: inicios de sesión, cambios administrativos, sincronizaciones, sondeos y errores. La búsqueda funciona por usuario, objeto y evento. Las columnas se pueden ordenar y las páginas recorrer.

- `viewer`, `operator` y `admin`: consulta de registros;
- la administración y el borrado de registros no están disponibles en la interfaz web.

Los errores de conexión y ejecución de comandos se analizan mejor en los detalles de ejecución del dispositivo correspondiente, donde se conservan la etapa, el transporte y el resultado de cada comando.

![Registro de eventos de la aplicación y de auditoría](../images/logs.png)

## Settings

**Settings** contiene el idioma de la interfaz, parámetros de ejecución, programación diaria global, modo de clave maestra, rutas de SQLite y Git, Git remoto, copia de seguridad y restauración. Esta sección solo está disponible para `admin`.

**Save** guarda el formulario. Los parámetros de sondeo y el idioma se aplican inmediatamente. Cambiar las rutas de almacenamiento requiere **Restart and apply**; los archivos existentes no se mueven automáticamente. El cambio del modo de clave maestra se aplica después de reiniciar el servicio o el contenedor.

![Parámetros de ejecución, idioma y programación de sondeo](../images/settings-execution.png)

Para Git remoto están disponibles **Check connection** y **Push now**. La copia de seguridad y la restauración se describen en una [guía independiente](backup-restore.md).

## Sources

**Sources** importa inventario desde CSV, PostgreSQL, MySQL, SQLite o NetBox. Esta sección solo está disponible para `admin`.

- **Connection** define el tipo y los parámetros de conexión;
- **Field mapping** asigna columnas CSV o SQL; la asignación de NetBox es fija;
- **Schedule** controla la sincronización diaria y las políticas para dispositivos nuevos, que regresan y ausentes.

![Asignación de campos de la fuente de inventario](../images/source-device.png)

**Save** guarda la fuente sin abrir el inventario importado. **Preview** guarda y sincroniza la fuente y después abre el inventario. Las rutas CSV o SQLite se refieren al servidor NetConfig, no al equipo del administrador.

## Credentials

**Credentials** solo está disponible para `admin` y contiene dos pestañas:

- **Login groups** — nombres de usuario y contraseñas de dispositivos reutilizables;
- **Enable passwords** — grupos ordenados de contraseñas de modo privilegiado.

![Formulario del grupo de credenciales del dispositivo](../images/credentials.png)

El ID del grupo es permanente; el nombre visible y los secretos se pueden cambiar. Un campo de secreto vacío durante la edición conserva el valor actual. Una contraseña guardada no vuelve a mostrarse en el navegador.

## SSH jump host

**SSH jump host** configura un servidor SSH intermedio para dispositivos a los que el servidor NetConfig no puede acceder directamente. Esta sección solo está disponible para `admin`.

Se admiten contraseña y clave privada SSH con passphrase opcional. **Test connection** se conecta únicamente al host de salto y no contacta con el dispositivo de red. Después de crear el servidor, seleccione **SSH via jump host** y ese servidor en la regla de asignación. La limitación actual de la comprobación de claves de host se describe en [Seguridad](security.md).

## Profiles

**Profiles** define comandos, archivos de salida, tiempos de espera, patrones de indicadores, CLI interactiva y modo enable. Esta sección solo está disponible para `admin`.

- **Commands per session**, **Delay between sessions** y **Maximum sessions** dividen un sondeo largo entre varias conexiones;
- **Replacements** enmascara valores cambiantes o confidenciales;
- **Output post-processing** configura el análisis opcional de resultados en una tabla;
- **Test** comprueba el perfil editado en un dispositivo seleccionado sin instantáneas ni commits de Git.

![Ejemplo de perfil de sondeo de dispositivo](../images/profile-mikrotik.png)

Los cambios se aplican a los nuevos sondeos después de **Save**; las instantáneas existentes no cambian. Para más información, consulte [Perfiles de sondeo](getting-started/profiles.md).

## Assignment rules

**Assignment rules** vincula registros del inventario con un perfil, un grupo de credenciales y métodos de conexión ordenados. Esta sección solo está disponible para `admin`.

Una regla tiene en cuenta la fuente, el fabricante y una lista de modelos separados por comas. Los valores menores de **Priority** se comprueban primero y se aplica la primera coincidencia. **Add method** añade un método alternativo y las flechas cambian el orden. Después de cambiar una regla, sincronice la fuente para aplicarla a los dispositivos importados.

![Regla de asignación y métodos de conexión](../images/assignment-rule.png)

## Access

**Access** solo está disponible para `admin` y contiene cuatro pestañas:

- **Accounts** — crear usuarios locales, cambiar contraseña, rol y estado activo y eliminar registros seleccionados;
- **LDAP** — servidores de directorio, asignaciones de grupos a roles, comprobación y sincronización;
- **RADIUS** — servidores UDP, shared secrets y asignaciones de `Class` o `Filter-Id` a roles;
- **Sign-in policy** — orden de Local, LDAP y RADIUS, métodos permitidos y requisitos TOTP independientes.

![Política de inicio de sesión y requisitos de TOTP](../images/sign-in-policy.png)

La longitud mínima de una contraseña local es de 12 caracteres. La configuración detallada se describe en [Seguridad](security.md).

## Statistics

**Statistics** está disponible para todos los roles y se actualiza automáticamente cada 30 segundos. **Refresh** actualiza los datos cuando se solicita. Puede seleccionar **24 hours**, **7 days** o **30 days**.

Las tarjetas muestran el número de dispositivos, estados correctos y problemáticos y dispositivos sin sondeos completados. Debajo se muestran el total de ejecuciones, sondeos con cambios, evolución diaria, categorías de errores y dispositivos problemáticos. Al seleccionar un dispositivo problemático se abre su historial.

![Estadísticas de dispositivos, sondeos y errores](../images/statistics.png)

## Hora del sondeo y hora del cambio de instantánea

**Last poll** muestra el último sondeo. Una versión de instantánea registra cuándo se guardó un contenido concreto. Si la hora del sondeo es más reciente, pero la versión es la misma, NetConfig comprobó correctamente el dispositivo y no encontró cambios.

| Resultado | Significado |
| --- | --- |
| **Not polled yet** | El dispositivo todavía no tiene ningún sondeo completado. |
| **Data received** | Los comandos se ejecutaron; el contenido recopilado no cambió. |
| **Data received, changes detected** | Los comandos se ejecutaron y se guardó una nueva versión de configuración. |
| **Not all data received** | Algunos comandos fallaron; revise los resultados individuales. |
| **Could not retrieve data** | No se obtuvo un resultado utilizable; revise los intentos de conexión y la categoría del error. |
| **Polling cancelled** | La ejecución se canceló; este resultado no sustituye la configuración guardada. |

La secuencia completa de configuración inicial se describe en [Primeros pasos](getting-started.md).
