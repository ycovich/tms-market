package repository

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"market/services/orders/internal/model"
)

type Postgres struct{ pool *pgxpool.Pool }

func NewPostgres(pool *pgxpool.Pool) Postgres { return Postgres{pool: pool} }
func (r Postgres) Create(ctx context.Context, order *model.Order) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `insert into orders (customer_id,idempotency_key,total) values ($1,$2,$3) returning id`, order.CustomerID, order.Key, order.Total).Scan(&order.ID); err != nil {
			return err
		}
		for _, line := range order.Lines {
			if _, err := tx.Exec(ctx, `insert into order_items (order_id,product_id,quantity,price) values ($1,$2,$3,$4)`, order.ID, line.ProductID, line.Quantity, line.Price); err != nil {
				return err
			}
		}
		return nil
	})
}
func (r Postgres) ByID(ctx context.Context, id int64) (model.Order, error) {
	var order model.Order
	err := r.pool.QueryRow(ctx, `select id,customer_id,idempotency_key,total from orders where id=$1`, id).Scan(&order.ID, &order.CustomerID, &order.Key, &order.Total)
	if err != nil {
		return order, err
	}
	rows, err := r.pool.Query(ctx, `select product_id,quantity,price from order_items where order_id=$1 order by product_id`, id)
	if err != nil {
		return order, err
	}
	order.Lines, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Line, error) {
		var line model.Line
		return line, row.Scan(&line.ProductID, &line.Quantity, &line.Price)
	})
	return order, err
}
func (r Postgres) ByKey(ctx context.Context, key string) (model.Order, error) {
	var id int64
	if err := r.pool.QueryRow(ctx, `select id from orders where idempotency_key=$1`, key).Scan(&id); err != nil {
		return model.Order{}, err
	}
	return r.ByID(ctx, id)
}
