package orders

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type Repository struct{}

func NewRepository() Repository {
	return Repository{}
}

func (Repository) Create(ctx context.Context, tx pgx.Tx, order *Order) error {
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
