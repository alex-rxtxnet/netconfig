# Configuración

La mayoría de las configuraciones de tiempo de ejecución las administra un administrador en la interfaz de usuario web.Los cambios son versionados y auditados.La API nunca devuelve los secretos del dispositivo después de guardarlos.

## Fuentes de inventario

Abra **Fuentes** y configure CSV, PostgreSQL o NetBox.Obtenga una vista previa de la fuente antes de la sincronización.Cada fuente posee sólo sus propios registros;una sincronización fallida o incompleta no reemplaza el inventario válido.

Las rutas CSV se refieren al servidor o contenedor NetConfig, no a la computadora del administrador.Las fuentes SQL aceptan una consulta `SELECT` o `WITH` de solo lectura.NetBox utiliza lecturas de dispositivos paginados y un token de solo lectura.Utilice HTTPS fuera de laboratorios aislados.

Para cada fuente, configure el mapeo de campos, un horario diario opcional y la política para dispositivos faltantes.Deshabilitar el sondeo conserva el historial de configuración.

## Credenciales y reglas de asignación

Cree un grupo de credenciales con el nombre de usuario y la contraseña del dispositivo.Si se requiere un modo privilegiado, cree un grupo ordenado de contraseña de habilitación.Luego cree una regla de asignación que coincida con la fuente, el proveedor y el modelo y seleccione:

- un perfil electoral;
- un grupo de credenciales;
- una lista ordenada de métodos y puertos SSH, Telnet o SSH-via-jump-host;
- una regla de prioridad.Los valores más bajos se ejecutan primero y gana la primera regla coincidente.

Habilite el sondeo para dispositivos nuevos y recurrentes en la política de origen y luego sincronice.El inventario sigue siendo de sólo lectura;Las asignaciones se cambian mediante reglas.

## Ejecución de sondeo

En **Configuración**, configure los dispositivos simultáneos, el tiempo de espera de conexión, el tiempo de espera total de ejecución y los reintentos.El programa diario global sondea los dispositivos activos pero no sincroniza las fuentes.Los horarios de origen se configuran por separado.

Un dispositivo no puede tener encuestas superpuestas.Las listas de comandos largas se pueden dividir en varias sesiones según el perfil.

## Almacenamiento y Git remoto

La base de datos SQLite almacena inventario, usuarios, configuraciones y estadísticas de ejecución.El directorio de Git almacena instantáneas sin procesar y procesadas con un historial de versiones.Los archivos existentes no se mueven automáticamente cuando cambian las rutas;es necesario reiniciar.

Los envíos remotos opcionales de Git se producen después de nuevas confirmaciones locales.Una falla remota no descarta la instantánea local.Configure la URL del repositorio, la rama y las credenciales SSH o HTTP cifradas.

## Idioma de la interfaz

Inglés, ruso, alemán, español y chino simplificado están disponibles en **Configuración**.El idioma seleccionado se aplica a todos los usuarios.Consulte [Seguridad](security.md) y [Perfiles de sondeo](profiles.md).
