create table if not exists stock_reservations (
    id uuid primary key,
    idempotency_key text not null unique,
    request_hash text,
    expires_at timestamptz,
    status text not null check (status in ('pending', 'confirmed', 'released'))
);

create table if not exists stock_reservation_items (
    reservation_id uuid not null references stock_reservations(id) on delete cascade,
    product_id bigint not null references products(id),
    quantity integer not null check (quantity > 0),
    price bigint not null check (price > 0),
    primary key (reservation_id, product_id)
);

alter table stock_reservations add column if not exists request_hash text;
alter table stock_reservations add column if not exists expires_at timestamptz;

update stock_reservations
set request_hash = coalesce(request_hash, 'legacy:' || id::text),
    expires_at = coalesce(expires_at, now())
where request_hash is null or expires_at is null;

alter table stock_reservations alter column request_hash set not null;
alter table stock_reservations alter column expires_at set not null;
