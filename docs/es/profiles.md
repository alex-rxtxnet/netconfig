# Perfiles de encuesta

Los perfiles son controladores de dispositivos editables.Definen comandos, solicitudes de conexión, procesamiento por lotes, reemplazos y análisis de tablas opcional.Los cambios se aplican a nuevas encuestas sin reiniciar NetConfig.Se conservan las versiones del perfil.

## Comandos y sesiones

Cada comando tiene una ID estable, un comando CLI, un nombre de archivo de salida, un tiempo de espera y un indicador requerido.Un comando requerido fallido hace que la encuesta no sea exitosa.Utilice `commands_per_session` para dividir una larga lista de comandos entre reconexiones;`0` ejecuta todos los comandos en una sola conexión.Configure el retraso y el máximo de sesiones para proteger dispositivos lentos.

Los comandos de configuración inicial se ejecutan después de iniciar sesión y se habilitan en cada conexión.Su resultado no se guarda como una instantánea.Por ejemplo, los dispositivos Cisco pueden usar `terminal length 0`.

## CLI interactiva y habilitar

Telnet utiliza el motor interactivo.SSH utiliza la ejecución de una sola vez a menos que se configure un modo de activación o solicitud, en cuyo caso abre un shell PTY.Las indicaciones utilizan expresiones regulares de Go:

```yaml
prompt: '[>#]\s*$'
login_prompt: '(?i)(login|username):\s*$'
password_prompt: '(?i)password:\s*$'
setup_commands:
  - terminal length 0
enable:
  enabled: true
  command: enable
  credential_id: network-enable
```

Las contraseñas habilitadas se almacenan en grupos de credenciales cifradas, no en el perfil.Se prueban en el orden configurado.

## Reemplazos

Las reglas de reemplazo enmascaran secretos y eliminan valores volátiles antes de compararlos y almacenarlos.Las reglas van de arriba a abajo;Los grupos de captura se pueden insertar con `${1}`.Evite que valores como el tiempo de actividad, los contadores o el cambio de marcas de tiempo creen cambios de configuración falsos.

## Análisis de salida

El posprocesamiento opcional puede filtrar u omitir líneas, producir filas a partir de grupos de expresiones regulares con nombre, dividir resultados delimitados o leer columnas de ancho fijo.La última operación debe producir una tabla.La salida sin procesar se conserva incluso cuando falla el análisis.Los errores del analizador tienen su propia categoría de resultados.

Utilice **Prueba** para seleccionar un dispositivo y ejecutar el perfil sin crear ejecuciones operativas, instantáneas o confirmaciones de Git.Revise cada comando y sesión antes de asignar ampliamente el perfil.Consulte [Configuración](configuration.md).
