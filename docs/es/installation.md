# Instalación

## Requisitos

Utilice un host Linux con Docker Engine y Docker Compose v2. NetConfig almacena el estado persistente en volúmenes con nombre. Antes de actualizar, haga copias de seguridad de la base de datos y del historial de instantáneas.

## Inicio rápido de Docker Compose

Compose descarga la imagen oficial `rxtxnet/netconfig:latest` desde Docker Hub. Cree una clave maestra local única; nunca se incluye en Git ni en la imagen.

```bash
git clone https://github.com/alex-rxtxnet/netconfig.git
cd netconfig
openssl rand -hex 32 > master_key
chmod 444 master_key
docker compose up -d
```

El contenedor sirve la interfaz web y la API en el puerto 8080 y monta `master_key` como solo lectura. Para producción, colóquelo detrás de un proxy inverso HTTPS.

## Primer administrador

Con volúmenes vacíos, Compose crea el administrador inicial `admin/admin`. Inicie sesión y **cambie esta contraseña inmediatamente**.

Para elegir otras credenciales iniciales, establezca tanto `NETCONFIG_BOOTSTRAP_ADMIN` como `NETCONFIG_BOOTSTRAP_PASSWORD` antes del primer inicio con una base de datos vacía. Estas variables nunca restablecen un usuario ni una base de datos existentes.

Los volúmenes `netconfig-database` y `netconfig-snapshots` conservan los datos de la aplicación. Haga copias de seguridad de ambos volúmenes y de `master_key`: sin la clave no se pueden recuperar las credenciales cifradas.

## Actualización

Conserve la misma clave maestra y los volúmenes persistentes. Para fijar una versión concreta en lugar de `latest`, establezca `NETCONFIG_VERSION` antes de descargar:

```bash
export NETCONFIG_VERSION=v0.1.0
docker compose pull
docker compose up -d
```

## Desarrollo local

NetConfig requiere Go 1.26 o posterior, Git y Node.js 22 para la interfaz web. Consulte [Desarrollo](development.md). Siguiente: [Configuración](configuration.md).
