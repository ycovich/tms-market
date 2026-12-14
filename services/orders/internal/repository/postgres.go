package repository

import (
	"context"

	"market/services/orders/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) Postgres {
	return Postgres{pool: pool}
}

func (r Postgres) Claim(ctx context.Context, order *model.Order) (bool, error) {
	claimed := false
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
insert into orders (customer_id, idempotency_key, request_hash, status)
values ($1, $2, $3, 'pending')
on conflict (idempotency_key) do nothing
returning id`, order.CustomerID, order.Key, order.RequestHash).Scan(&order.ID)
		if err == pgx.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}

		claimed = true
		order.Status = "pending"
		for _, line := range order.Lines {
			if _, err = tx.Exec(ctx, `
insert into order_items (order_id, product_id, quantity, price)
values ($1, $2, $3, 0)`, order.ID, line.ProductID, line.Quantity); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	if claimed {
		return true, nil
	}

	existing, err := r.ByKey(ctx, order.Key)
	if err != nil {
		return false, err
	}
	*order = existing
	return false, nil
}

func (r Postgres) AttachReservation(ctx context.Context, order *model.Order) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
update orders
set reservation_id = $2, total = $3
where id = $1 and status = 'pending' and (reservation_id is null or reservation_id = $2)`, order.ID, order.ReservationID, order.Total)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}

		for _, line := range order.Lines {
			tag, err := tx.Exec(ctx, `
update order_items
set price = $3
where order_id = $1 and product_id = $2`, order.ID, line.ProductID, line.Price)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return pgx.ErrNoRows
			}
		}
		return nil
	})
}

func (r Postgres) SetStatus(ctx context.Context, orderID int64, status string) error {
	tag, err := r.pool.Exec(ctx, `update orders set status = $2 where id = $1`, orderID, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r Postgres) ByID(ctx context.Context, id int64) (model.Order, error) {
	var order model.Order
	err := r.pool.QueryRow(ctx, `
select id, customer_id, idempotency_key, request_hash, coalesce(reservation_id::text, ''), status, total
from orders where id = $1`, id).Scan(
		&order.ID,
		&order.CustomerID,
		&order.Key,
		&order.RequestHash,
		&order.ReservationID,
		&order.Status,
		&order.Total,
	)
	if err != nil {
		return order, err
	}

	rows, err := r.pool.Query(ctx, `select product_id, quantity, price from order_items where order_id = $1 order by product_id`, id)
	if err != nil {
		return order, err
	}
	order.Lines, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Line, error) {
		var line model.Line
		err := row.Scan(&line.ProductID, &line.Quantity, &line.Price)
		return line, err
	})
	return order, err
}

func (r Postgres) ByKey(ctx context.Context, key string) (model.Order, error) {
	var id int64
	if err := r.pool.QueryRow(ctx, `select id from orders where idempotency_key = $1`, key).Scan(&id); err != nil {
		return model.Order{}, err
	}
	return r.ByID(ctx, id)
}
