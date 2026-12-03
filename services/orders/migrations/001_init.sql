create table if not exists orders (
    id bigint generated always as identity primary key,
    customer_id bigint not null,
    idempotency_key text not null unique,
    total bigint not null check (total > 0)
);
create table if not exists order_items (
    order_id bigint not null references orders(id) on delete cascade,
    product_id bigint not null,
    quantity integer not null check (quantity > 0),
    price bigint not null check (price > 0),
    primary key (order_id, product_id)
);
