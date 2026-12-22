# Perfiles de sondeo

Los perfiles son controladores de dispositivos editables. Se crean y modifican mediante formularios en **Profiles**, y las versiones activas se almacenan en la base de datos de NetConfig. No se necesitan archivos YAML independientes para configurar dispositivos.

Un perfil define comandos, indicadores CLI, ejecución por lotes, reemplazos y análisis opcional de tablas. Los cambios se aplican a los nuevos sondeos sin reiniciar NetConfig. Las versiones de los perfiles se conservan.

## Creación de un perfil

Abra **Profiles → New profile**. Introduzca un identificador permanente en **New profile ID** y un nombre descriptivo en **Name**. El identificador se utiliza después en las reglas de asignación de dispositivos.

Cada comando tiene un identificador estable, un comando CLI, un nombre de archivo de salida, un tiempo de espera y un indicador de obligatoriedad. El fallo de un comando obligatorio hace que el sondeo no sea correcto. **Commands per session** divide una lista larga de comandos entre varias conexiones; `0` ejecuta todos los comandos en una conexión. **Delay between sessions** y **Maximum sessions** protegen los dispositivos lentos.

Los comandos de **Initial session commands** se ejecutan después del inicio de sesión en cada conexión. Su resultado no se guarda como instantánea. Por ejemplo, en dispositivos Cisco se puede utilizar `terminal length 0`.

## Ejemplo de perfil de MikroTik RouterOS

Este ejemplo muestra cómo completar el formulario para un dispositivo concreto. Los comandos y los indicadores serán diferentes en otras plataformas.

Introduzca `mikrotik-routeros` en **New profile ID** y `MikroTik RouterOS` en **Name**. Mantenga **Commands per session** en `0` para ejecutar todos los comandos en una conexión. En la primera fila de comandos, establezca:

- **ID**: `config`;
- **Command**: `export compact`;
- **File**: `config.txt`;
- **Timeout**: `60s`;
- **Required**: activado.

![Formulario del perfil de MikroTik RouterOS](../../images/profile-mikrotik.png)

Active **Interactive CLI** para que NetConfig espere el indicador de RouterOS antes de enviar el comando. En **CLI prompt (regex)**, introduzca:

```text
\[[^\]\r\n]+@[^\]\r\n]+\] > $
```

Esta expresión coincide con indicadores como `[netconfig@MikroTik] >`. Deje los comandos iniciales de sesión vacíos para este ejemplo. Seleccione **Test** para comprobar el perfil y después **Save**.

## CLI interactiva y enable

Telnet utiliza el mecanismo interactivo. SSH ejecuta los comandos individualmente, salvo que se configure un indicador interactivo o enable; en esos casos se abre un shell PTY. **CLI prompt (regex)**, **Login prompt** y **Password prompt** utilizan expresiones regulares Go RE2. El campo opcional **Continue prompt after connection** define un indicador adicional que debe procesarse antes de ejecutar comandos.

Para dispositivos con modo de privilegios elevados, active **Enter privileged enable mode**, indique el comando de transición, como `enable`, y seleccione un grupo en **Enable password group**. Las contraseñas enable se almacenan en grupos de credenciales cifrados, no en el perfil. Se prueban en el orden configurado.

## Reemplazos

Las reglas de la pestaña **Replacements** enmascaran secretos y eliminan valores cambiantes antes de la comparación y el almacenamiento. Las reglas se aplican de arriba abajo; los grupos de captura se insertan mediante `${1}`. Valores como el tiempo de actividad, los contadores y las marcas de tiempo cambiantes no deben crear falsos cambios de configuración.

## Análisis de resultados

El posprocesamiento opcional puede filtrar u omitir líneas, crear filas a partir de grupos con nombre de expresiones regulares, dividir resultados por delimitadores o leer columnas de ancho fijo. La última operación debe generar una tabla. El resultado sin procesar se conserva incluso si el análisis falla. Los errores del analizador tienen una categoría de resultado independiente.

Utilice **Test** para seleccionar un dispositivo y comprobar el perfil sin crear ejecuciones operativas, instantáneas ni commits de Git. Revise cada comando y sesión antes de asignar el perfil a un gran número de dispositivos.
