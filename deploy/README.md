# Локальный запуск Market

Из корня репозитория:

```sh
cp deploy/env.example deploy/.env
make services-up
curl -fsS -o /dev/null -w 'HTTP %{http_code}\n' http://127.0.0.1:8081/readyz
```

Compose запускает три PostgreSQL для покупателей, товаров и заказов, Redis, MongoDB, три gRPC-сервиса и HTTP-шлюз `backoffice`. `deploy/.env` содержит пароль локальных баз и исключён из Git. Пример пароля подходит для этого окружения. Внутренние сервисы работают без TLS, HTTP API доступен только на loopback-адресе.

Посмотреть состояние контейнеров и журнал заказов:

```sh
docker compose -f deploy/compose.services.yaml ps
docker compose -f deploy/compose.services.yaml logs orders
```

Если внешний порт занят, остановите приложение, которое использует порт 8081, либо поменяйте первый номер порта в значении `127.0.0.1:8081:8081` в [Compose-файле](compose.services.yaml) и используйте этот номер в запросах.

```sh
make services-down
```

Данные в Docker-томах доступны при следующем запуске.
