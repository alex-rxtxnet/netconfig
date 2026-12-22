# Instalación

## Requisitos

La instalación requiere Linux y Docker Compose. NetConfig almacena el estado persistente en volúmenes con nombre. Antes de actualizar, cree [copias de seguridad](backup-restore.md) de la base de datos y del historial de instantáneas.

## Instalación

Docker Compose descarga la imagen oficial `rxtxnet/netconfig:latest` desde Docker Hub. Cree una clave maestra local única; no se incluye en Git ni en la imagen.

```bash
git clone https://github.com/alex-rxtxnet/netconfig.git
cd netconfig
openssl rand -hex 32 > master_key
chmod 444 master_key
docker compose up -d
```

## Primer inicio de sesión

Abra `http://localhost:8080` en el host Docker o `http://<dirección-del-servidor>:8080` desde su red. Docker Compose monta `master_key` como solo lectura y utiliza los volúmenes persistentes `netconfig-database` y `netconfig-snapshots`.

Con una base de datos vacía, Docker Compose crea el administrador inicial `admin/admin`. Inicie sesión y **cambie esta contraseña inmediatamente** siguiendo la [guía de primeros pasos](getting-started.md).

Para definir otras credenciales iniciales, cree un archivo `.env` en el directorio del proyecto antes del primer inicio:

```dotenv
NETCONFIG_BOOTSTRAP_ADMIN=admin
NETCONFIG_BOOTSTRAP_PASSWORD=XXXXXXX
```

Sustituya `XXXXXXX` por su propia contraseña única. Ambas variables son obligatorias conjuntamente. Solo se aplican con una base de datos vacía y nunca restablecen un usuario existente. No publique `.env`.

## HTTPS

Para utilizar HTTPS, dirija un proxy inverso al puerto HTTP `8080` de NetConfig. No es necesario configurar TLS ni variables adicionales dentro de la aplicación. El proxy inverso debe enviar el encabezado estándar `X-Forwarded-Proto`; cuando su valor es `https`, NetConfig marca automáticamente la cookie de sesión con el indicador `Secure`.

## Clave maestra y datos

Haga copias de seguridad de ambos almacenes y conserve `master_key` por separado: si se pierde la clave, las credenciales cifradas no se pueden recuperar. No añada `master_key` ni `.env` a Git.

A continuación: [Primeros pasos](getting-started.md) y [Configuración](configuration.md).
