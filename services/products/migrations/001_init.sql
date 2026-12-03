create table if not exists products (
    id bigint generated always as identity primary key,
    name text not null,
    price bigint not null check (price > 0),
    stock integer not null default 0 check (stock >= 0)
);
