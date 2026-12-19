# Documentación de NetConfig

NetConfig recopila configuraciones de dispositivos de red a través de SSH y Telnet, almacena resultados y estados de sondeo y mantiene el historial de configuración en Git.

## Empieza aquí

- [Instalación](installation.md): ejecute NetConfig con Docker Compose y cree el primer administrador.
- [Configuración](configuration.md): fuentes de inventario, credenciales, reglas de conexión, sondeo y almacenamiento.
- [Seguridad](security.md): modos de clave maestra, secretos cifrados, usuarios y TLS.
- [Copia de seguridad y restauración](backup-restore.md): archivos SQLite y Git y sus comprobaciones de coherencia.
- [Perfiles de sondeo](profiles.md): comandos, sesiones por lotes, mensajes, reemplazos y análisis de resultados.
- [Desarrollo](development.md): construye, prueba y contribuye.

## Comprender los resultados de las encuestas

**Datos recibidos** significa que la recopilación actual se completó, incluso cuando la configuración no se modifica.**Datos recibidos, cambios detectados** significa además que se guardó una nueva versión de Git.**No se recibieron todos los datos** significa que algunos comandos fallaron.**No se pudieron recuperar los datos** significa que no se obtuvo ningún resultado utilizable.Abra la ejecución del dispositivo para ver los resultados de los comandos, los intentos de conexión y la categoría de error real.

## Idiomas de la documentación

[Inglés](../en/index.md) · [Русский](../ru/index.md) · [Deutsch](../de/index.md) · [Español](../es/index.md) · [简体中文](../zh-CN/index.md)
