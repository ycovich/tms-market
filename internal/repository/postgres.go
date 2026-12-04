package repository

import (
	"context"

	"market/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (r *Postgres) CreateProduct(ctx context.Context, product *model.Product) error {
	return r.pool.QueryRow(ctx, `
insert into products (name, price, stock)
values ($1, $2, $3)
returning id`, product.Name, product.Price, product.Stock).Scan(&product.ID)
}

func (r *Postgres) ProductByID(ctx context.Context, productID int64) (model.Product, error) {
	var product model.Product
	err := r.pool.QueryRow(ctx, `
select id, name, price, stock
from products
where id = $1`, productID).Scan(&product.ID, &product.Name, &product.Price, &product.Stock)

	return product, err
}

func (r *Postgres) CreateCustomer(ctx context.Context, customer *model.Customer) error {
	return r.pool.QueryRow(ctx, `
insert into customers (name)
values ($1)
returning id`, customer.Name).Scan(&customer.ID)
}
