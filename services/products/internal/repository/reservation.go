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
insert into stock_reservations (id, idempotency_key, request_hash, expires_at, status)
values ($1, $2, $3, $4, 'pending')`, reservation.ID, reservation.Key, reservation.RequestHash, reservation.ExpiresAt); err != nil {
			return err
		}

		for i := range reservation.Lines {
			line := &reservation.Lines[i]
			if err := tx.QueryRow(ctx, `
update products
set stock = stock - $2
where id = $1 and stock >= $2
returning price`, line.ProductID, line.Quantity).Scan(&line.Price); err != nil {
				if err == pgx.ErrNoRows {
					return model.ErrInsufficientStock
				}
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
	err := r.pool.QueryRow(ctx, `
select id::text, idempotency_key, request_hash, expires_at, status
from stock_reservations
where idempotency_key = $1`, key).Scan(&reservation.ID, &reservation.Key, &reservation.RequestHash, &reservation.ExpiresAt, &reservation.Status)
	if err != nil {
		return reservation, err
	}

	reservation.Lines, err = reservationLines(ctx, r.pool, reservation.ID)
	return reservation, err
}

func reservationLines(ctx context.Context, db interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, id string) ([]model.ReservationLine, error) {
	rows, err := db.Query(ctx, `
select product_id, quantity, price
from stock_reservation_items
where reservation_id = $1
order by product_id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.ReservationLine, error) {
		var line model.ReservationLine
		err := row.Scan(&line.ProductID, &line.Quantity, &line.Price)
		return line, err
	})
}

func (r Postgres) Confirm(ctx context.Context, reservationID string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var status string
		var expired bool
		if err := tx.QueryRow(ctx, `
select status, expires_at <= now()
from stock_reservations
where id = $1
for update`, reservationID).Scan(&status, &expired); err != nil {
			return err
		}
		switch {
		case status == "confirmed":
			return nil
		case status == "released" || expired:
			return model.ErrReservationExpired
		case status != "pending":
			return pgx.ErrNoRows
		}
		_, err := tx.Exec(ctx, `update stock_reservations set status = 'confirmed' where id = $1`, reservationID)
		return err
	})
}

func (r Postgres) Release(ctx context.Context, reservationID string) ([]int64, error) {
	return r.release(ctx, reservationID, false)
}

func (r Postgres) ReleaseExpired(ctx context.Context, reservationID string) ([]int64, error) {
	return r.release(ctx, reservationID, true)
}

func (r Postgres) release(ctx context.Context, reservationID string, expiredOnly bool) ([]int64, error) {
	var productIDs []int64
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var state string
		var expired bool
		if err := tx.QueryRow(ctx, `
select status, expires_at <= now()
from stock_reservations
where id = $1
for update`, reservationID).Scan(&state, &expired); err != nil {
			return err
		}
		if state == "released" || (expiredOnly && (state != "pending" || !expired)) {
			return nil
		}
		if state != "pending" {
			return pgx.ErrNoRows
		}

		lines, err := reservationLines(ctx, tx, reservationID)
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

func (r Postgres) ExpiredReservations(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
select id::text
from stock_reservations
where status = 'pending' and expires_at <= now()
order by expires_at
limit 100`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (string, error) {
		var id string
		err := row.Scan(&id)
		return id, err
	})
}

func (r Postgres) Reopen(ctx context.Context, reservation *model.Reservation) error {
	nextExpiry := reservation.ExpiresAt
	current := *reservation
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var expired bool
		if err := tx.QueryRow(ctx, `
select status, expires_at, expires_at <= now()
from stock_reservations
where id = $1
for update`, reservation.ID).Scan(&current.Status, &current.ExpiresAt, &expired); err != nil {
			return err
		}
		var err error
		current.Lines, err = reservationLines(ctx, tx, current.ID)
		if err != nil {
			return err
		}

		switch current.Status {
		case "confirmed":
			return nil
		case "pending":
			if !expired {
				return nil
			}
		case "released":
			for i := range current.Lines {
				line := &current.Lines[i]
				if err := tx.QueryRow(ctx, `
update products
set stock = stock - $2
where id = $1 and stock >= $2
returning price`, line.ProductID, line.Quantity).Scan(&line.Price); err != nil {
					if err == pgx.ErrNoRows {
						return model.ErrInsufficientStock
					}
					return err
				}
				if _, err := tx.Exec(ctx, `
update stock_reservation_items
set price = $3
where reservation_id = $1 and product_id = $2`, current.ID, line.ProductID, line.Price); err != nil {
					return err
				}
			}
		default:
			return pgx.ErrNoRows
		}

		if _, err := tx.Exec(ctx, `
update stock_reservations
set status = 'pending', expires_at = $2
where id = $1`, current.ID, nextExpiry); err != nil {
			return err
		}
		current.Status = "pending"
		current.ExpiresAt = nextExpiry
		return nil
	})
	if err == nil {
		*reservation = current
	}
	return err
}
