# Market

Это учебный интернет-магазин на Go. В предыдущих коммитах он рос как обычный слоистый монолит: сначала появился каталог, затем покупатели и заказы.

На этапе модульного монолита код распределили по трём областям.

```text
internal/
  products/    товары и остатки
  customers/   покупатели
  orders/      оформление заказов
  httpapi/     внешний HTTP API
  store/       запуск миграций
```

Внутри каждой области находятся свои модели, работа с базой и правила. Области общаются через небольшие интерфейсы. Например, заказы не знают, как устроено хранение товаров: им достаточно операции списания остатка.

Это уже модульный монолит, потому что у кода появились явные границы. Но приложение по-прежнему:

- собирается в один исполняемый файл;
- запускается одним процессом;
- использует одну базу PostgreSQL;
- оформляет заказ одной транзакцией.

## Как оформляется заказ с резервом

У сервисов `orders` и `products` отдельные базы. `orders` хранит заказ, а `products` решает, хватает ли товара, и меняет доступный остаток у себя.

Покупатель заказывает две пачки чая из пяти. После проверки покупателя `orders` вызывает `ReserveStock` по gRPC и передаёт ключ запроса, товар и количество. `products` одной транзакцией уменьшает доступный остаток с пяти до трёх и записывает резерв. В ответе приходят ID резерва и цены на момент резервирования. [Вызов из `orders`](services/orders/internal/client/products.go) · [Запись резерва](services/products/internal/repository/reservation.go)

`orders` считает сумму по этим ценам, сохраняет заказ в состоянии `pending` и подтверждает резерв по его ID. При подтверждении остаток остаётся равным трём. После подтверждения заказ переходит в `created`. Если сохранение или подтверждение завершится ошибкой, `orders` попытается освободить резерв. При освобождении две пачки снова доступны для покупки. [Оформление заказа](services/orders/internal/service/create.go)

Если ответ на `ReserveStock` потерялся до сохранения заказа, при повторе с тем же ключом `products` вернёт уже записанный резерв. Остаток по-прежнему равен трём. Если заказ уже сохранён, `orders` вернёт найденную запись. [Поиск резерва по ключу](services/products/internal/service/reserve.go)

## Документация сервисного слоя

| Пакет | Документация |
|---|---|
| [`internal/customers`](internal/customers) | [`internal/customers/readme`](internal/customers/readme/README.md) |
| [`internal/products`](internal/products) | [`internal/products/readme`](internal/products/readme/README.md) |
| [`internal/orders`](internal/orders) | [`internal/orders/readme`](internal/orders/readme/README.md) |
| [`services/customers/internal/service`](services/customers/internal/service) | [`services/customers/internal/service/readme`](services/customers/internal/service/readme/README.md) |
| [`services/products/internal/service`](services/products/internal/service) | [`services/products/internal/service/readme`](services/products/internal/service/readme/README.md) |
| [`services/orders/internal/service`](services/orders/internal/service) | [`services/orders/internal/service/readme`](services/orders/internal/service/readme/README.md) |

## Запуск

Создайте файл `deploy/.env`:

```text
POSTGRES_PASSWORD=market
```

Затем выполните:

```sh
make up
curl localhost:8080/healthz
```

## Доступные запросы

- `POST /products` — добавить товар;
- `GET /products/{id}` — получить товар;
- `POST /customers` — добавить покупателя;
- `POST /orders` — оформить заказ;
- `GET /healthz` — проверить, что приложение работает.

Цена и сумма заказа хранятся целыми числами в копейках.
