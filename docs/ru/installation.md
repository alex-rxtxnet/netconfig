# Установка

## Требования

Используйте хост Linux с Docker Engine и Docker Compose v2. NetConfig хранит постоянное состояние в именованных томах. Перед обновлением создайте резервные копии базы данных и истории снимков.

## Быстрый старт Docker Compose

Compose загружает официальный образ `rxtxnet/netconfig:latest` из Docker Hub. Создайте уникальный локальный master key: он не попадает в Git или образ.

```bash
git clone https://github.com/alex-rxtxnet/netconfig.git
cd netconfig
openssl rand -hex 32 > master_key
chmod 444 master_key
docker compose up -d
```

Контейнер предоставляет Web UI и API на порту 8080 и монтирует `master_key` только для чтения. В рабочей сети разместите приложение за HTTPS reverse proxy.

## Первый администратор

При пустых томах Compose создаёт начального администратора `admin/admin`. Войдите и **немедленно смените этот пароль**.

Чтобы задать другие начальные учётные данные, установите обе переменные `NETCONFIG_BOOTSTRAP_ADMIN` и `NETCONFIG_BOOTSTRAP_PASSWORD` до первого запуска с пустой базой. Эти переменные никогда не сбрасывают существующего пользователя или базу.

Тома `netconfig-database` и `netconfig-snapshots` сохраняют данные приложения. Создавайте резервные копии обоих томов и `master_key`: при потере ключа зашифрованные учётные данные восстановить невозможно.

## Обновление

Сохраните тот же master key и постоянные тома. Чтобы закрепить конкретный релиз вместо `latest`, задайте `NETCONFIG_VERSION` перед загрузкой:

```bash
export NETCONFIG_VERSION=v0.1.0
docker compose pull
docker compose up -d
```

## Локальная разработка

NetConfig требует Go 1.26 или новее, Git и Node.js 22 для Web UI. См. [Разработка](development.md). Далее: [Конфигурация](configuration.md).
