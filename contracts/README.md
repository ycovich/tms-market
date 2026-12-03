# contracts

`market/contracts` — отдельный Go module с versioned gRPC contracts.

```sh
make generate-proto
```

Здесь нет database code, business models или service implementation. Generated Go code используется всеми services.
