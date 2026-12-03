package service

import (
	"context"
	"errors"
	"sort"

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
	requested = append([]model.Line(nil), requested...)
	sort.Slice(requested, func(i, j int) bool { return requested[i].ProductID < requested[j].ProductID })
	for i, line := range requested {
		if line.ProductID <= 0 || line.Quantity <= 0 {
			return model.Order{}, ErrInvalid
		}
		if i > 0 && requested[i-1].ProductID == line.ProductID {
			return model.Order{}, ErrInvalid
		}
	}

	order := model.Order{
		CustomerID:  customerID,
		Key:         key,
		RequestHash: requestHash(customerID, requested),
		Lines:       requested,
	}
	desiredHash := order.RequestHash
	claimed, err := s.repository.Claim(ctx, &order)
	if err != nil {
		return model.Order{}, err
	}
	if !claimed {
		if order.RequestHash != desiredHash {
			return model.Order{}, ErrConflict
		}
		return s.resume(ctx, order)
	}

	if err = s.customers.Exists(ctx, customerID); err != nil {
		if errors.Is(err, model.ErrCustomerNotFound) {
			_ = s.repository.SetStatus(ctx, order.ID, "cancelled")
		}
		return model.Order{}, err
	}

	return s.reserveAndConfirm(ctx, order)
}
