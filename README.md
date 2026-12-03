# Market

Это учебный интернет-магазин на Go. В предыдущих коммитах он рос как обычный слоистый монолит: сначала появился каталог, затем покупатели и заказы.

В этом коммите возможности приложения не изменились. Изменилась организация кода: вместо общих слоёв появились три самостоятельные области.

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
