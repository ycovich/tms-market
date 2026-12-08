# Market: от монолита к микросервисам

Это учебный интернет-магазин на Go. Его главная часть — не только итоговый код, но и история коммитов. По ней можно проследить, как одно приложение постепенно меняет архитектуру, не превращаясь перед этим в неуправляемый код.

Путь проекта выглядит так:

```text
слоистый монолит → модульный монолит → микросервисы
```

## Как читать историю

Начните с команды:

```sh
git log --reverse --oneline
```

### 1. Слоистый монолит

Монолит с первого коммита разделён на модели, работу с базой, правила приложения и HTTP-обработчики. Следующие коммиты показывают его обычное развитие:

- `Start layered market monolith` — каталог товаров;
- `Add customers to layered monolith` — покупатели;
- `Add atomic order placement` — оформление заказа одной транзакцией.

На этом этапе приложение запускается одним процессом и использует одну базу PostgreSQL. При этом код уже аккуратно разделён по ответственности.

### 2. Модульный монолит

Коммит `Introduce modular monolith` не добавляет новую возможность. Он перегруппировывает тот же код по предметным областям: товары, покупатели и заказы.

Приложение всё ещё запускается одним процессом, но у каждой области появляются свои модели, правила и работа с данными. Связи между областями проходят через небольшие интерфейсы.

### 3. Микросервисы

Дальше области по одной выходят из монолита:

1. появляются общие gRPC-контракты;
2. отдельно запускается сервис покупателей;
3. затем — сервис товаров;
4. затем — сервис заказов;
5. внешний HTTP API переезжает в `backoffice`;
6. простая транзакция заказа заменяется резервированием товара между сервисами;
7. старый монолит удаляется, когда больше не нужен;
8. выгрузка отзывов становится потоковой от MongoDB до HTTP-клиента.

Чтобы запустить старый этап, скопируйте хеш нужного коммита из журнала и выполните:

```sh
git switch --detach <хеш-коммита>
```

Вернуться к последней версии:

```sh
git switch main
```

## Документация сервисного слоя

Подробное поведение находится рядом с кодом каждого сервиса. Индекс ведёт к отдельным заметкам о возможностях.

| Сервисный пакет | Документация |
|---|---|
| [`services/customers/internal/service`](services/customers/internal/service) | [`services/customers/internal/service/readme`](services/customers/internal/service/readme/README.md) |
| [`services/products/internal/service`](services/products/internal/service) | [`services/products/internal/service/readme`](services/products/internal/service/readme/README.md) |
| [`services/orders/internal/service`](services/orders/internal/service) | [`services/orders/internal/service/readme`](services/orders/internal/service/readme/README.md) |

Потоковая выгрузка отзывов описана рядом с gRPC transport: [`services/products/internal/transport/grpc/README.md`](services/products/internal/transport/grpc/README.md).

## Что находится в последней версии

```text
клиент
  │ HTTP
  ▼
backoffice
  ├── customers ── PostgreSQL
  ├── products  ── PostgreSQL + Redis + MongoDB
  └── orders    ── PostgreSQL
```

`backoffice` принимает обычные HTTP-запросы. Внутри системы он обращается к остальным сервисам по gRPC.

- `customers` хранит покупателей;
- `products` хранит товары и остатки в PostgreSQL, кеширует товары в Redis и сохраняет отзывы в MongoDB;
- `orders` оформляет заказы и хранит их состояние;
- `contracts` содержит описание сообщений и методов gRPC;
- `shared` содержит небольшой общий код для подключения к PostgreSQL, миграций, журналирования и проверки состояния.

Сервисы не импортируют внутренний код друг друга. У каждого сервиса свой модуль Go, своя база и свои миграции.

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

## Требования

Для полного локального запуска нужны Docker и Compose v2. Для сборки и тестов вне контейнеров нужен Go 1.25. `protoc` и Go-плагины требуются только для повторной генерации уже сохранённого gRPC-кода; проверенные версии перечислены в [`contracts/README.md`](contracts/README.md).

## Быстрый запуск

Нужен запущенный Docker с поддержкой Compose.

```sh
cp deploy/env.example deploy/.env
make services-up
curl localhost:8081/readyz
```

Ответ без ошибки означает, что все сервисы готовы принимать запросы. Первый запуск может занять несколько минут, потому что Docker собирает образы и загружает PostgreSQL, Redis и MongoDB.

Остановить проект:

```sh
make services-down
```

Данные останутся в Docker-томах и будут доступны при следующем запуске.

## Пример работы

Создать покупателя:

```sh
curl -X POST localhost:8081/customers \
  -H 'Content-Type: application/json' \
  -d '{"name":"Анна"}'
```

Создать товар стоимостью 500 копеек:

```sh
curl -X POST localhost:8081/products \
  -H 'Content-Type: application/json' \
  -d '{"name":"Чай","price":500,"stock":10}'
```

Оформить заказ, подставив полученные идентификаторы покупателя и товара:

```sh
curl -X POST localhost:8081/orders \
  -H 'Content-Type: application/json' \
  -d '{
    "customer_id":1,
    "idempotency_key":"order-demo-1",
    "lines":[{"product_id":1,"quantity":2}]
  }'
```

Цена товара и сумма заказа всегда передаются в копейках, без дробной части.

Потоково выгрузить отзывы товара в формате NDJSON:

```sh
curl -N localhost:8081/products/1/reviews/stream
```

## HTTP API

| Метод | Путь | Назначение |
|---|---|---|
| `POST` | `/customers` | создать покупателя |
| `GET` | `/customers/{id}` | получить покупателя |
| `POST` | `/products` | создать товар |
| `GET` | `/products/{id}` | получить товар |
| `POST` | `/products/{id}/reviews` | добавить отзыв |
| `GET` | `/products/{id}/reviews` | получить страницу отзывов |
| `GET` | `/products/{id}/reviews/stream` | выгрузить отзывы потоком NDJSON |
| `POST` | `/orders` | оформить заказ |
| `GET` | `/orders/{id}` | получить заказ |
| `GET` | `/healthz` | проверить, что `backoffice` запущен |
| `GET` | `/readyz` | проверить связь со всеми сервисами |

## Проверка проекта

Быстрые тесты всех модулей:

```sh
make test
```

Интеграционные тесты сами поднимают временные PostgreSQL и MongoDB через Docker:

```sh
make test-integration
```

Сборка всех четырёх программ:

```sh
make build
```

Проверка правил границ находится в `shared/architecture`: тест завершится ошибкой, если один сервис начнёт импортировать внутренний код другого.
