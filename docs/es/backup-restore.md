# Copia de seguridad y restauración

NetConfig tiene dos componentes de almacenamiento independientes:

- SQLite contiene inventario, usuarios, configuraciones y estadísticas de sondeo.
- Git contiene archivos de instantáneas e historial de cambios de configuración.

Descargue ambos en **Configuración → Almacenamiento**.Los archivos comprimidos se generan en un directorio temporal y no se conservan en el servidor.No hay programación ni rotación automática de copias de seguridad.Los archivos SQLite contienen datos confidenciales;guárdelos de forma segura.Ninguno de los archivos contiene la clave maestra.

## Copia de seguridad consistente

Para operaciones de rutina, descargue los archivos SQLite y Git juntos y registre la versión de lanzamiento.Guarde la llave maestra original en un lugar protegido separado.Remote Git no reemplaza la copia de seguridad de SQLite.

## Restaurar

La restauración reemplaza solo el componente seleccionado y no crea una copia de seguridad.Descargue primero las copias de seguridad actuales.

1. Detenga el trabajo activo y seleccione el tipo de archivo correspondiente.
2. Restaure SQLite o Git a través del panel de almacenamiento.
3. Espere a que el servicio se reinicie y desbloquéelo con la clave original si el modo manual está activo.
4. Revise el informe de coherencia para los ID de dispositivos presentes solo en SQLite o solo en Git.
5. Verifique los usuarios, la configuración, las ejecuciones recientes, las vistas previas de instantáneas y una encuesta manual del dispositivo.

La verificación de claves almacenadas rechaza una clave incorrecta.Si se pierde la clave, los secretos cifrados existentes no se pueden descifrar;restaurar los archivos de configuración por sí solo no los recupera.

## Antes de las actualizaciones

Realice una copia de seguridad de ambos componentes, conserve volúmenes y registre etiquetas de imágenes.Pruebe la recuperación en un entorno aislado antes de confiar en ella.No elimine la instalación anterior hasta que se haya verificado el estado, la autenticación, el historial y el sondeo.Consulte [Instalación](installation.md) y [Seguridad](security.md).
