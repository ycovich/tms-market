# services

Каждый каталог — отдельный Go module:

- `backoffice` — HTTP gateway;
- `customers` — customers gRPC service;
- `products` — products gRPC service;
- `orders` — orders gRPC service.

Services импортируют `market/contracts`, узкий infrastructure module `market/shared` и свои внешние dependencies. Они не импортируют код друг друга. Их можно проверить без root workspace:

```sh
for module in customers products orders backoffice; do
  (cd services/$module && GOWORK=off go test ./...)
done
```
