# deploy

Создайте local environment file:

```sh
cp deploy/env.example deploy/.env
```

Запуск microservices:

```sh
make services-up
curl localhost:8081/readyz
```

Остановка:

```sh
make services-down
```

Compose запускает отдельные PostgreSQL databases для customers, products и orders, Redis, MongoDB, три gRPC services и backoffice HTTP gateway.

Deployment предназначен только для local development: HTTP не требует authentication, internal gRPC использует plaintext transport, а наружу публикуется только loopback port backoffice.
