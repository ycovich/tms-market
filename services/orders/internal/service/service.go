package service

import (
	"context"
	"errors"

	"market/services/orders/internal/model"
)

var ErrInvalid = errors.New("invalid order")

type Repository interface {
	Create(ctx context.Context, order *model.Order) error
	SetStatus(ctx context.Context, orderID int64, status string) error
	ByID(ctx context.Context, orderID int64) (model.Order, error)
	ByKey(ctx context.Context, key string) (model.Order, error)
}

type Customers interface {
	Exists(ctx context.Context, customerID int64) error
}

type Products interface {
	Reserve(ctx context.Context, key string, lines []model.Line) (model.Reservation, error)
	Confirm(ctx context.Context, reservationID string) error
	Release(ctx context.Context, reservationID string) error
}

type Service struct {
	repository Repository
	customers  Customers
	products   Products
}

func New(repository Repository, customers Customers, products Products) *Service {
	return &Service{repository: repository, customers: customers, products: products}
}
