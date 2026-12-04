# deploy

Для local запуска создайте `deploy/.env`:

```text
POSTGRES_PASSWORD=market
```

`make up` запускает PostgreSQL и monolith. `make down` оставляет database data в volume.
