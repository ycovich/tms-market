# market

Go monorepo, который показывает evolution из Git history:

```text
monolith → modular monolith → independent microservices
```

Final HEAD содержит только microservices. Monolith и modular-monolith stages остаются в предыдущих commits.

## Структура

```text
market/
  contracts/                  standalone protobuf module
  shared/                     narrow infrastructure module
  services/
    backoffice/               HTTP gateway
    customers/                customers gRPC service
    products/                 products, Redis, MongoDB, reservations
    orders/                   distributed order workflow
  deploy/
  go.work
```

Каждый domain service имеет собственные `go.mod`, `cmd`, `internal` layers, migrations, tests и PostgreSQL database. `backoffice` — исключение: это stateless HTTP gateway с `cmd`, gRPC clients и HTTP transport.

Services не импортируют код друг друга. Общими являются только:

- `market/contracts` — versioned gRPC contracts;
- `market/shared` — logger, PostgreSQL connection, migration runner и gRPC health helper.

## История развития

| Commit | Что меняется |
|---|---|
| `Initial market monolith` | один HTTP process, PostgreSQL и atomic order transaction |
| `Introduce modular monolith` | products, customers и orders получают ownership и interfaces |
| `Add gRPC contracts module` | `.proto` и generated code выделяются в отдельный module |
| `Extract customers service` | первым из monolith выходит customers service |
| `Extract products service with Redis and MongoDB` | products получает отдельный process, database, cache и reviews |
| `Extract orders service` | orders переходит на gRPC clients к customers и products |
| `Add backoffice gateway and service deployment` | внешний HTTP API переезжает в gateway, появляется Compose topology |
| `Add stock reservation workflow` | distributed order использует additive migrations и reserve/confirm/release |
| `Harden services and remove legacy runtime` | recovery, readiness, migration ledger, cleanup и final microservices-only HEAD |
| `Polish configuration and money safety` | typed environment handling, checked totals и persistence mapping cleanup |
| `Fix pending order persistence` | additive default migration и real PostgreSQL claim test |

```sh
git log --reverse --oneline
```

## Документация сервисного слоя

| Пакет | Документация |
|---|---|
| [`services/customers/internal/service`](services/customers/internal/service) | [`services/customers/internal/service/readme`](services/customers/internal/service/readme/README.md) |
| [`services/products/internal/service`](services/products/internal/service) | [`services/products/internal/service/readme`](services/products/internal/service/readme/README.md) |
| [`services/orders/internal/service`](services/orders/internal/service) | [`services/orders/internal/service/readme`](services/orders/internal/service/readme/README.md) |

## Запуск

```sh
cp deploy/env.example deploy/.env
make services-up
curl localhost:8081/healthz
curl localhost:8081/readyz
```

Deployment запускает:

- отдельные PostgreSQL databases для customers, products и orders;
- Redis для product cache;
- MongoDB для reviews;
- customers, products и orders gRPC services;
- backoffice HTTP gateway.

Internal gRPC ports доступны только внутри Docker network. Plaintext transport и отсутствие authentication предназначены только для local teaching environment.

## HTTP API

- `POST /customers`;
- `GET /customers/{id}`;
- `POST /products`;
- `GET /products/{id}`;
- `POST /products/{id}/reviews`;
- `GET /products/{id}/reviews?limit=20&offset=0`;
- `POST /orders`;
- `GET /orders/{id}`;
- `GET /healthz`;
- `GET /readyz`.

Prices and totals are integer kopecks.

## Как оформляется заказ с резервом

У сервисов `orders` и `products` отдельные базы. `orders` хранит состояние заказа, а `products` управляет доступным остатком. Когда покупатель заказывает две пачки чая из пяти, оформление проходит четыре шага.

| Шаг | Что меняется |
| --- | --- |
| `Claim` | `orders` сохраняет заказ в состоянии `pending` вместе с товарами, количеством и ключом запроса. Ключ позволяет найти тот же заказ при повторе. Все пять пачек ещё доступны. |
| `Reserve` | После проверки покупателя `orders` передаёт тот же ключ, товары и количества в `ReserveStock` по gRPC. `products` одной транзакцией уменьшает доступный остаток до трёх пачек и создаёт резерв на 15 минут. В ответе возвращаются ID резерва и цены на момент резервирования. |
| `AttachReservation` | `orders` считает сумму по полученным ценам и сохраняет цены, сумму и ID резерва в заказе. Заказ остаётся в состоянии `pending`. |
| `Confirm` | `orders` отправляет ID резерва в `products`. `products` подтверждает уже отложенные две пачки, поэтому доступный остаток остаётся равным трём. После подтверждения `orders` переводит заказ в `created`. |

Если `products` успел записать резерв, а ответ потерялся, повтор запроса с тем же ключом найдёт заказ в `pending`. Пока ID резерва отсутствует в заказе, `orders` повторяет `ReserveStock`. `products` возвращает действующий резерв по тому же ключу, и остаток остаётся равным трём. Если ID уже сохранён, `orders` продолжает с `Confirm`. [Продолжение заказа](services/orders/internal/service/resume.go) · [Повторное использование резерва](services/products/internal/service/reuse_reservation.go)

Если резерв истёк до подтверждения, фоновая задача `products` освобождает его и возвращает две пачки в доступный остаток. Если клиент повторит оформление после истечения резерва, `orders` попробует зарезервировать те же товары снова при наличии остатков. [Подтверждение заказа](services/orders/internal/service/confirm.go) · [Освобождение резерва](services/products/internal/service/release_expired.go)

[Оформление в `orders`](services/orders/internal/service/reserve_and_confirm.go) · [Транзакция в `products`](services/products/internal/repository/reservation.go)

## Проверка

```sh
make test
make test-integration
make build
make generate-proto
docker compose -f deploy/compose.services.yaml config --quiet
```

`make test` runs every module with `GOWORK=off`. `make test-integration` verifies migration adoption and reservation cleanup against real PostgreSQL. Boundary test in `shared/architecture` rejects cross-service imports.
