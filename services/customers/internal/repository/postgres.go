package repository

import (
	"context"

	"market/services/customers/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) Postgres {
	return Postgres{pool: pool}
}

func (r Postgres) Create(ctx context.Context, customer *model.Customer) error {
	return r.pool.QueryRow(ctx, `
insert into customers (name)
values ($1)
returning id`, customer.Name).Scan(&customer.ID)
}

func (r Postgres) ByID(ctx context.Context, customerID int64) (model.Customer, error) {
	var customer model.Customer
	err := r.pool.QueryRow(ctx, `
select id, name
from customers
where id = $1`, customerID).Scan(&customer.ID, &customer.Name)

	return customer, err
}
