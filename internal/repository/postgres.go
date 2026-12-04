package repository

import (
	"context"

	"market/internal/model"

	"github.com/jackc/pgx/v5"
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

func (r *Postgres) SellProduct(ctx context.Context, tx pgx.Tx, productID int64, quantity int) (int64, error) {
	var price int64
	err := tx.QueryRow(ctx, `
update products
set stock = stock - $2
where id = $1 and stock >= $2
returning price`, productID, quantity).Scan(&price)

	return price, err
}

func (r *Postgres) CreateCustomer(ctx context.Context, customer *model.Customer) error {
	return r.pool.QueryRow(ctx, `
insert into customers (name)
values ($1)
returning id`, customer.Name).Scan(&customer.ID)
}

func (r *Postgres) CustomerExists(ctx context.Context, tx pgx.Tx, customerID int64) error {
	var id int64
	return tx.QueryRow(ctx, `select id from customers where id = $1 for share`, customerID).Scan(&id)
}

func (r *Postgres) CreateOrder(ctx context.Context, tx pgx.Tx, order *model.Order) error {
	if err := tx.QueryRow(ctx, `
insert into orders (customer_id, total)
values ($1, $2)
returning id`, order.CustomerID, order.Total).Scan(&order.ID); err != nil {
		return err
	}

	for _, line := range order.Lines {
		if _, err := tx.Exec(ctx, `
insert into order_items (order_id, product_id, quantity, price)
values ($1, $2, $3, $4)`, order.ID, line.ProductID, line.Quantity, line.Price); err != nil {
			return err
		}
	}

	return nil
}
