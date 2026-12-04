package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"market/services/products/internal/model"
)

var (
	ErrInvalid  = errors.New("invalid product request")
	ErrConflict = errors.New("idempotency key payload conflict")
)

type Products interface {
	Create(ctx context.Context, product *model.Product) error
	ByID(ctx context.Context, productID int64) (model.Product, error)
	Sell(ctx context.Context, productID int64, quantity int) (model.Sale, error)
	Reserve(ctx context.Context, reservation *model.Reservation) error
	ReservationByKey(ctx context.Context, key string) (model.Reservation, error)
	Confirm(ctx context.Context, reservationID string) error
	Release(ctx context.Context, reservationID string) ([]int64, error)
	ReleaseExpired(ctx context.Context, reservationID string) ([]int64, error)
	Reopen(ctx context.Context, reservation *model.Reservation) error
	ExpiredReservations(ctx context.Context) ([]string, error)
}

type Reviews interface {
	Create(ctx context.Context, review model.Review) error
	ByProduct(ctx context.Context, productID int64, limit int, offset int64) ([]model.Review, int64, error)
	StreamByProduct(ctx context.Context, productID int64, yield func(model.Review) error) error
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

func reservationHash(lines []model.ReservationLine) string {
	hash := sha256.New()
	for _, line := range lines {
		_, _ = fmt.Fprintf(hash, "%d:%d|", line.ProductID, line.Quantity)
	}
	return hex.EncodeToString(hash.Sum(nil))
}
