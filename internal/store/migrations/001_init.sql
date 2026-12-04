create table products (
    id bigint generated always as identity primary key,
    name text not null,
    price bigint not null check (price > 0),
    stock integer not null default 0 check (stock >= 0)
);

create table customers (
    id bigint generated always as identity primary key,
    name text not null
);

create table orders (
    id bigint generated always as identity primary key,
    customer_id bigint not null references customers(id),
    total bigint not null check (total > 0),
    created_at timestamptz not null default now()
);

create table order_items (
    order_id bigint not null references orders(id) on delete cascade,
    product_id bigint not null references products(id),
    quantity integer not null check (quantity > 0),
    price bigint not null check (price > 0),
    primary key (order_id, product_id)
);
