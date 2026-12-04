package orders

import (
	"context"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
)

func (s *Service) Create(ctx context.Context, customerID int64, lines []Line) (Order, error) {
	if customerID <= 0 || len(lines) == 0 {
		return Order{}, ErrInvalid
	}

	order := Order{CustomerID: customerID, Lines: append([]Line(nil), lines...)}
	sort.Slice(order.Lines, func(i, j int) bool { return order.Lines[i].ProductID < order.Lines[j].ProductID })

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := s.buyers.Exists(ctx, tx, customerID); err != nil {
			return err
		}

		for i := range order.Lines {
			line := &order.Lines[i]
			if line.ProductID <= 0 || line.Quantity <= 0 {
				return ErrInvalid
			}

			price, _, err := s.catalog.Sell(ctx, tx, line.ProductID, line.Quantity)
			if err != nil {
				return err
			}
			line.Price = price
			order.Total += price * int64(line.Quantity)
		}
		if order.Total <= 0 {
			return fmt.Errorf("order total must be positive")
		}

		return s.repository.Create(ctx, tx, &order)
	})

	return order, err
}
