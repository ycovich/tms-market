alter table orders add column if not exists idempotency_key text;
alter table orders add column if not exists request_hash text;
alter table orders add column if not exists reservation_id uuid;
alter table orders add column if not exists status text;

update orders
set idempotency_key = coalesce(idempotency_key, 'legacy-order:' || id::text),
    request_hash = coalesce(request_hash, 'legacy:' || id::text),
    status = coalesce(status, 'created')
where idempotency_key is null or request_hash is null or status is null;

alter table orders alter column idempotency_key set not null;
alter table orders alter column request_hash set not null;
alter table orders alter column status set not null;
create unique index if not exists orders_idempotency_key_unique on orders(idempotency_key);

alter table orders drop constraint if exists orders_total_check;
alter table orders drop constraint if exists orders_total_non_negative;
alter table orders add constraint orders_total_non_negative check (total >= 0);

alter table orders drop constraint if exists orders_status_check;
alter table orders add constraint orders_status_check check (status in ('pending', 'created', 'cancelled'));

alter table order_items drop constraint if exists order_items_price_check;
alter table order_items drop constraint if exists order_items_price_non_negative;
alter table order_items add constraint order_items_price_non_negative check (price >= 0);
