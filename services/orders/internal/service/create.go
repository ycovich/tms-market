package service

import (
	"context"

	"market/services/orders/internal/model"
)

func (s *Service) Create(
	ctx context.Context,
	customerID int64,
	key string,
	requested []model.Line,
) (model.Order, error) {
	if customerID <= 0 || key == "" || len(requested) == 0 {
		return model.Order{}, ErrInvalid
	}
	if existing, err := s.repository.ByKey(ctx, key); err == nil {
		return existing, nil
	}
	if err := s.customers.Exists(ctx, customerID); err != nil {
		return model.Order{}, err
	}

	order := model.Order{
		CustomerID: customerID,
		Key:        key,
		Lines:      make([]model.Line, 0, len(requested)),
	}
	for _, request := range requested {
		if request.ProductID <= 0 || request.Quantity <= 0 {
			return model.Order{}, ErrInvalid
		}

		line, err := s.products.Sell(ctx, request.ProductID, request.Quantity)
		if err != nil {
			return model.Order{}, err
		}

		order.Lines = append(order.Lines, line)
		order.Total += line.Price * int64(line.Quantity)
	}
	if err := s.repository.Create(ctx, &order); err != nil {
		return model.Order{}, err
	}

	return order, nil
}
