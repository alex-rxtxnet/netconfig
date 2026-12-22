# Copia de seguridad y restauración

NetConfig utiliza dos almacenes independientes:

- SQLite — inventario, usuarios, ajustes y estadísticas de sondeo;
- Git — archivos de instantáneas e historial de cambios de configuración.

En **Settings → Storage**, seleccione **Download SQLite backup** y **Download Git backup**. El navegador descarga dos archivos independientes. Se crean en un directorio temporal y no permanecen en el servidor. No existe programación ni rotación automática de copias de seguridad.

![Descarga de archivos y restauración de SQLite y Git](../images/settings-backup.png)

El archivo SQLite contiene datos confidenciales y secretos cifrados, por lo que debe guardarse en un lugar protegido. Ningún archivo contiene la clave maestra: consérvela por separado.

## Copia de seguridad coherente

Para las copias periódicas, descargue los archivos SQLite y Git con el menor intervalo posible y registre la versión de NetConfig. Conserve la clave maestra original por separado en un lugar protegido. Git remoto no sustituye la copia de seguridad de SQLite.

## Restauración

La restauración sustituye únicamente el componente seleccionado y no crea automáticamente una copia de seguridad. Descargue primero los archivos actuales. El tamaño máximo del archivo cargado es 512 MiB y su tipo debe corresponder al almacén seleccionado.

1. Detenga el trabajo activo y espere a que finalicen los sondeos en curso.
2. En **Configuration and statistics (SQLite)** o **Snapshot history (Git)**, seleccione **Choose archive** y el archivo correspondiente.
3. Confirme la sustitución con **Restore SQLite** o **Restore Git**. NetConfig comprobará el archivo y la integridad de SQLite o del repositorio Git, sustituirá el almacén seleccionado y reiniciará el servicio.
4. Espere a que vuelva a estar disponible e inicie sesión de nuevo. Si el modo manual está activado, desbloquee primero el almacén con la clave original.
5. Revise el informe **SQLite and Git consistency after restore**: enumera los ID de dispositivos presentes solo en SQLite o solo en Git. Las incoherencias no se corrigen automáticamente.
6. Compruebe usuarios, ajustes, ejecuciones recientes, visualización de instantáneas y sondeo manual.

La restauración por sí sola no comprueba si el archivo SQLite pertenece a la clave maestra actual. Al iniciarse, NetConfig verifica la clave de instalación; una clave incorrecta no permite desbloquear los secretos. Incluso tras un inicio correcto, compruebe la conexión con un dispositivo y con los servicios externos. Si la clave se pierde, los secretos cifrados existentes no se pueden descifrar; restaurar únicamente los archivos de configuración no los recupera.

## Antes de actualizar

Haga copias de ambos componentes, conserve los volúmenes y registre las etiquetas de las imágenes. Pruebe la recuperación en un entorno aislado antes de confiar en ella. No elimine la instalación anterior hasta comprobar el funcionamiento, la autenticación, el historial y el sondeo.

Consulte [Instalación](installation.md) y [Seguridad](security.md).
