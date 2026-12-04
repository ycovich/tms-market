package products

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return Repository{pool: pool}
}

func (r Repository) Create(ctx context.Context, product *Product) error {
	return r.pool.QueryRow(ctx, `
insert into products (name, price, stock)
values ($1, $2, $3)
returning id`, product.Name, product.Price, product.Stock).Scan(&product.ID)
}

func (r Repository) ByID(ctx context.Context, id int64) (Product, error) {
	var product Product
	err := r.pool.QueryRow(ctx, `
select id, name, price, stock
from products
where id = $1`, id).Scan(&product.ID, &product.Name, &product.Price, &product.Stock)

	return product, err
}

func (r Repository) Sell(ctx context.Context, tx pgx.Tx, productID int64, quantity int) (int64, int, error) {
	var price int64
	var stock int
	err := tx.QueryRow(ctx, `
update products
set stock = stock - $2
where id = $1
returning price, stock`, productID, quantity).Scan(&price, &stock)

	return price, stock, err
}
