# Установка

## Требования

Для установки используются Linux и Docker Compose. NetConfig хранит постоянное состояние в именованных томах. Перед обновлением создайте [резервные копии](backup-restore.md) базы данных и истории снимков.

## Установка

Docker Compose загружает официальный образ `rxtxnet/netconfig:latest` из Docker Hub. Создайте уникальный локальный мастер-ключ: он не попадает в Git или образ.

```bash
git clone https://github.com/alex-rxtxnet/netconfig.git
cd netconfig
openssl rand -hex 32 > master_key
chmod 444 master_key
docker compose up -d
```

## Первый вход

Откройте `http://localhost:8080` на хосте Docker или `http://<адрес-сервера>:8080` из своей сети. Docker Compose монтирует `master_key` только для чтения и использует постоянные тома `netconfig-database` и `netconfig-snapshots`.

При пустой базе Docker Compose создаёт начального администратора `admin/admin`. Войдите и **немедленно смените этот пароль** по [руководству первоначальной настройки](getting-started.md).

Чтобы задать другие начальные учётные данные, до первого запуска создайте в каталоге проекта файл `.env`:

```dotenv
NETCONFIG_BOOTSTRAP_ADMIN=admin
NETCONFIG_BOOTSTRAP_PASSWORD=XXXXXXX
```

Замените `XXXXXXX` на свой уникальный пароль. Обе переменные обязательны вместе. Они применяются только при пустой базе и никогда не сбрасывают существующего пользователя. Не публикуйте `.env`.

## HTTPS

Для работы через HTTPS достаточно направить reverse proxy на HTTP-порт `8080` NetConfig. Настраивать TLS и дополнительные переменные внутри приложения не нужно. Reverse proxy должен передавать стандартный заголовок `X-Forwarded-Proto`; при значении `https` NetConfig автоматически помечает session cookie флагом `Secure`.

## Мастер-ключ и данные

Создавайте резервные копии обоих хранилищ и отдельно сохраняйте `master_key`: при потере ключа зашифрованные учётные данные восстановить невозможно. Не добавляйте `master_key` и `.env` в Git.

Далее: [Первоначальная настройка](getting-started.md) и [Конфигурация](configuration.md).
