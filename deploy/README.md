# Локальное развёртывание

Создайте локальный файл окружения:

```sh
cp deploy/env.example deploy/.env
```

Запустите сервисы:

```sh
make services-up
curl localhost:8081/readyz
```

Остановите сервисы:

```sh
make services-down
```

Compose запускает отдельные базы PostgreSQL для покупателей, товаров и заказов, Redis, MongoDB, три gRPC-сервиса и HTTP-шлюз `backoffice`.

Это окружение предназначено только для локальной разработки: HTTP не требует аутентификации, внутренний gRPC работает без TLS, а наружу публикуется только loopback-порт `backoffice`.
