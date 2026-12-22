# Sondeo e historial de cambios

## Sincronización y sondeo

Después de la sincronización, abra **Devices** y seleccione el dispositivo importado. Compruebe el perfil, el grupo de credenciales y el método de conexión asignados y seleccione **Poll now**.

![Dispositivo preparado para el sondeo manual](../../images/manual-poll.png)

Espere a que finalice la ejecución. El primer sondeo correcto guarda los resultados de los comandos y crea el historial de configuración. Si falla, abra los detalles de ejecución en lugar de iniciar repetidamente el mismo sondeo.

## Resultado sin cambios

Seleccione **Poll now** de nuevo sin cambiar nada en el dispositivo. **Data received** significa que el nuevo sondeo finalizó correctamente, pero la configuración coincidía con la anterior y no fue necesario un nuevo commit de Git.

![Sondeo correcto sin cambios de configuración](../../images/poll-unchanged.png)

La hora del último sondeo se actualiza mientras la versión de configuración permanece igual. Es un funcionamiento normal, no una página bloqueada.

## Cambio controlado

Solo en el dispositivo de laboratorio, añada o modifique un comentario inofensivo. Repita el sondeo. **Data received, changes detected** significa que NetConfig obtuvo el resultado y guardó una nueva versión.

No realice este paso en equipos de producción sin un cambio aprobado y un plan de reversión.

## Historial y comparación de versiones

Seleccione el dispositivo y abra su historial de sondeos. Elija las dos versiones que desea comparar. El diff debe contener únicamente su comentario y los cambios normales del resultado operativo generado por el dispositivo.

![Comparación de versiones de configuración](../../images/configuration-diff.png)

La marca de tiempo de la instantánea muestra cuándo se obtuvo esa versión. Tiene un significado diferente de la hora del último sondeo correcto.

## Detalles de ejecución

Abra una ejecución para ver los intentos de conexión, el transporte y el puerto seleccionados, los resultados de cada comando, las sesiones, los tiempos de espera y los errores. Un error de autenticación SSH, un host inaccesible y un fallo de comando son situaciones diferentes que requieren acciones distintas.

![Detalles de la ejecución del sondeo](../../images/run-details.png)

## Ajustes y pasos siguientes

En **Settings**, configure la concurrencia, los tiempos de espera de conexión y ejecución, los reintentos y la programación diaria opcional. Las programaciones de sincronización de fuentes se configuran por separado en **Sources**.

![Parámetros de sondeo, programación e idioma de la interfaz](../../images/settings-execution.png)
