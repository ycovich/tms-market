# Сервисы

Каждый каталог — отдельный Go-модуль:

- `backoffice` — HTTP-шлюз;
- `customers` — gRPC-сервис покупателей;
- `products` — gRPC-сервис товаров;
- `orders` — gRPC-сервис заказов.

Сервисы импортируют `market/contracts`, узкий инфраструктурный модуль `market/shared` и собственные внешние зависимости. Они не импортируют код друг друга. Из корня репозитория их можно проверить без workspace:

```sh
for module in customers products orders backoffice; do
  (cd services/$module && GOWORK=off go test ./...)
done
```
