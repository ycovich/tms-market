package repository

import (
	"context"

	"market/services/products/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) Postgres {
	return Postgres{pool: pool}
}

func (r Postgres) Create(ctx context.Context, product *model.Product) error {
	return r.pool.QueryRow(ctx, `
insert into products (name, price, stock)
values ($1, $2, $3)
returning id`, product.Name, product.Price, product.Stock).Scan(&product.ID)
}

func (r Postgres) ByID(ctx context.Context, productID int64) (model.Product, error) {
	var product model.Product
	err := r.pool.QueryRow(ctx, `
select id, name, price, stock
from products
where id = $1`, productID).Scan(&product.ID, &product.Name, &product.Price, &product.Stock)

	return product, err
}

func (r Postgres) Sell(ctx context.Context, productID int64, quantity int) (model.Sale, error) {
	sale := model.Sale{ProductID: productID, Quantity: quantity}
	err := r.pool.QueryRow(ctx, `
update products
set stock = stock - $2
where id = $1 and stock >= $2
returning price, stock`, productID, quantity).Scan(&sale.Price, &sale.StockAfter)
	if err == pgx.ErrNoRows {
		return model.Sale{}, model.ErrInsufficientStock
	}
	return sale, err
}
