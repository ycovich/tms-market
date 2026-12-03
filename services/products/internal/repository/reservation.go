package repository

import (
	"context"
	"sort"

	"market/services/products/internal/model"

	"github.com/jackc/pgx/v5"
)

func (r Postgres) Reserve(ctx context.Context, reservation *model.Reservation) error {
	sort.Slice(reservation.Lines, func(i, j int) bool {
		return reservation.Lines[i].ProductID < reservation.Lines[j].ProductID
	})

	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
insert into stock_reservations (id, idempotency_key, status)
values ($1, $2, 'pending')`, reservation.ID, reservation.Key); err != nil {
			return err
		}

		for i := range reservation.Lines {
			line := &reservation.Lines[i]
			if err := tx.QueryRow(ctx, `
update products
set stock = stock - $2
where id = $1 and stock >= $2
returning price`, line.ProductID, line.Quantity).Scan(&line.Price); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
insert into stock_reservation_items (reservation_id, product_id, quantity, price)
values ($1, $2, $3, $4)`, reservation.ID, line.ProductID, line.Quantity, line.Price); err != nil {
				return err
			}
		}

		return nil
	})
}

func (r Postgres) ReservationByKey(ctx context.Context, key string) (model.Reservation, error) {
	var reservation model.Reservation
	if err := r.pool.QueryRow(ctx, `
select id::text, idempotency_key, status
from stock_reservations
where idempotency_key = $1`, key).Scan(&reservation.ID, &reservation.Key, &reservation.Status); err != nil {
		return reservation, err
	}

	rows, err := r.pool.Query(ctx, `
select product_id, quantity, price
from stock_reservation_items
where reservation_id = $1
order by product_id`, reservation.ID)
	if err != nil {
		return reservation, err
	}
	reservation.Lines, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.ReservationLine, error) {
		var line model.ReservationLine
		return line, row.Scan(&line.ProductID, &line.Quantity, &line.Price)
	})

	return reservation, err
}

func (r Postgres) Confirm(ctx context.Context, reservationID string) error {
	tag, err := r.pool.Exec(ctx, `
update stock_reservations
set status = 'confirmed'
where id = $1 and status in ('pending', 'confirmed')`, reservationID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r Postgres) Release(ctx context.Context, reservationID string) ([]int64, error) {
	var productIDs []int64
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var state string
		if err := tx.QueryRow(ctx, `select status from stock_reservations where id = $1 for update`, reservationID).Scan(&state); err != nil {
			return err
		}
		if state == "released" {
			return nil
		}
		if state != "pending" {
			return pgx.ErrNoRows
		}

		rows, err := tx.Query(ctx, `select product_id, quantity from stock_reservation_items where reservation_id = $1 order by product_id`, reservationID)
		if err != nil {
			return err
		}
		lines, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.ReservationLine, error) {
			var line model.ReservationLine
			return line, row.Scan(&line.ProductID, &line.Quantity)
		})
		if err != nil {
			return err
		}

		for _, line := range lines {
			if _, err := tx.Exec(ctx, `update products set stock = stock + $2 where id = $1`, line.ProductID, line.Quantity); err != nil {
				return err
			}
			productIDs = append(productIDs, line.ProductID)
		}
		_, err = tx.Exec(ctx, `update stock_reservations set status = 'released' where id = $1`, reservationID)
		return err
	})

	return productIDs, err
}
