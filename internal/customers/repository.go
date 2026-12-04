package customers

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

func (r Repository) Create(ctx context.Context, customer *Customer) error {
	return r.pool.QueryRow(ctx, `
insert into customers (name)
values ($1)
returning id`, customer.Name).Scan(&customer.ID)
}

func (r Repository) Exists(ctx context.Context, tx pgx.Tx, customerID int64) error {
	var id int64
	return tx.QueryRow(ctx, `select id from customers where id = $1 for share`, customerID).Scan(&id)
}
