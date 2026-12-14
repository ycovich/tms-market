# HTTP API Market

Запустите магазин по инструкции из [README](../README.md). Запросы ниже отправляются в `backoffice` на `http://127.0.0.1:8081`. Цена и итог передаются целым числом в копейках. Например, `500` — это 5 рублей.

## Создайте покупателя и товар

В примерах `-i` выводит строку статуса и заголовки вместе с телом ответа.

```sh
curl -si http://127.0.0.1:8081/customers \
  -H 'Content-Type: application/json' \
  -d '{"name":"Анна"}'

curl -si http://127.0.0.1:8081/products \
  -H 'Content-Type: application/json' \
  -d '{"name":"Чай","price":500,"stock":10}'
```

Оба запроса должны вернуть `201 Created`. Возьмите `id` из каждого ответа. В следующих командах замените `1` на фактические номера покупателя и товара.

## Оформите заказ и повторите запрос

```sh
customer_id=1
product_id=1
order_key="market-demo-${customer_id}-${product_id}"

curl -si http://127.0.0.1:8081/orders \
  -H 'Content-Type: application/json' \
  -d "{\"customer_id\":${customer_id},\"idempotency_key\":\"${order_key}\",\"lines\":[{\"product_id\":${product_id},\"quantity\":2}]}"

curl -si "http://127.0.0.1:8081/products/${product_id}"
```

Первый ответ — `201 Created`, заказ со статусом `created` и итогом `1000`. Второй ответ показывает остаток `8`. Повторите обе команды `curl` с тем же ключом и количеством. Сервис вернёт тот же `id` заказа, остаток снова будет `8`.

Теперь поменяйте только `quantity` с `2` на `3` в запросе заказа. С прежним ключом вы получите `409 Conflict`. Для новой покупки используйте новый ключ.

## Прочитайте отзывы

```sh
curl -si "http://127.0.0.1:8081/products/${product_id}/reviews" \
  -H 'Content-Type: application/json' \
  -d '{"author":"Анна","rating":5,"comment":"Хороший чай"}'

curl -sN "http://127.0.0.1:8081/products/${product_id}/reviews/stream"
```

Поток возвращает NDJSON — по одному JSON-объекту на строку. Клиент может читать отзывы по мере поступления. Обычный `GET` без `/stream` возвращает одну страницу в JSON.

## Маршруты

| Метод | Путь | Результат |
| --- | --- | --- |
| POST | `/customers` | Новый покупатель |
| GET | `/customers/{id}` | Покупатель |
| POST | `/products` | Новый товар |
| GET | `/products/{id}` | Товар и текущий остаток |
| POST | `/products/{id}/reviews` | Новый отзыв |
| GET | `/products/{id}/reviews?limit=20&offset=0` | Страница отзывов и общее количество |
| GET | `/products/{id}/reviews/stream` | Поток отзывов |
| POST | `/orders` | Заказ с ценами на момент покупки |
| GET | `/orders/{id}` | Заказ по номеру |
| GET | `/healthz` | Пустой ответ с кодом `200`, если шлюз отвечает |
| GET | `/readyz` | Пустой ответ с кодом `200`, если внутренние сервисы доступны |

У обычной ошибки API тело имеет вид `{"error":"текст ошибки"}`. Например, `400` означает ошибку входных данных, `404` — отсутствие ресурса, `409` — конфликт с текущим состоянием, `503` — временную недоступность. Преобразование ошибок находится в [`writeResult`](../services/backoffice/internal/transport/http.go).
