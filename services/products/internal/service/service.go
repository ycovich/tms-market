package service

import (
	"context"
	"errors"

	"market/services/products/internal/model"
)

var ErrInvalid = errors.New("invalid product request")

type Products interface {
	Create(ctx context.Context, product *model.Product) error
	ByID(ctx context.Context, productID int64) (model.Product, error)
	Sell(ctx context.Context, productID int64, quantity int) (model.Sale, error)
	Reserve(ctx context.Context, reservation *model.Reservation) error
	ReservationByKey(ctx context.Context, key string) (model.Reservation, error)
	Confirm(ctx context.Context, reservationID string) error
	Release(ctx context.Context, reservationID string) ([]int64, error)
}

type Reviews interface {
	Create(ctx context.Context, review model.Review) error
	ByProduct(ctx context.Context, productID int64) ([]model.Review, error)
}

type Cache interface {
	Get(ctx context.Context, productID int64) (model.Product, bool)
	Set(ctx context.Context, product model.Product)
	Delete(ctx context.Context, productID int64)
}

type Service struct {
	products Products
	reviews  Reviews
	cache    Cache
}

func New(products Products, reviews Reviews, cache Cache) *Service {
	return &Service{products: products, reviews: reviews, cache: cache}
}
