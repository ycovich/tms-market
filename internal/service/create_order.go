package service

import (
	"context"
	"fmt"
	"sort"

	"market/internal/model"

	"github.com/jackc/pgx/v5"
)

func (s *Service) CreateOrder(ctx context.Context, customerID int64, lines []model.OrderLine) (model.Order, error) {
	if customerID <= 0 || len(lines) == 0 {
		return model.Order{}, ErrInvalidOrder
	}

	order := model.Order{CustomerID: customerID, Lines: append([]model.OrderLine(nil), lines...)}
	sort.Slice(order.Lines, func(i, j int) bool {
		return order.Lines[i].ProductID < order.Lines[j].ProductID
	})

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := s.customers.CustomerExists(ctx, tx, customerID); err != nil {
			return err
		}

		for index := range order.Lines {
			line := &order.Lines[index]
			if line.ProductID <= 0 || line.Quantity <= 0 {
				return ErrInvalidOrder
			}

			price, err := s.products.SellProduct(ctx, tx, line.ProductID, line.Quantity)
			if err != nil {
				return err
			}
			line.Price = price
			order.Total += price * int64(line.Quantity)
		}
		if order.Total <= 0 {
			return fmt.Errorf("order total must be positive")
		}

		return s.orders.CreateOrder(ctx, tx, &order)
	})

	return order, err
}
