package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"

	"market/services/orders/internal/model"
)

var (
	ErrInvalid    = errors.New("invalid order")
	ErrConflict   = errors.New("idempotency key payload conflict")
	ErrInProgress = errors.New("order is still in progress")
	ErrCancelled  = errors.New("order is cancelled")
)

type Repository interface {
	Claim(ctx context.Context, order *model.Order) (bool, error)
	AttachReservation(ctx context.Context, order *model.Order) error
	SetStatus(ctx context.Context, orderID int64, status string) error
	ByID(ctx context.Context, orderID int64) (model.Order, error)
}

type Customers interface {
	Exists(ctx context.Context, customerID int64) error
}

type Products interface {
	Reserve(ctx context.Context, key string, lines []model.Line) (model.Reservation, error)
	Confirm(ctx context.Context, reservationID string) error
}

type Service struct {
	repository Repository
	customers  Customers
	products   Products
}

func New(repository Repository, customers Customers, products Products) *Service {
	return &Service{repository: repository, customers: customers, products: products}
}

func applyReservation(order *model.Order, reservation model.Reservation) error {
	order.ReservationID = reservation.ID
	order.Lines = reservation.Lines
	order.Total = 0
	for _, line := range order.Lines {
		if line.Price <= 0 || line.Quantity <= 0 || line.Price > math.MaxInt64/int64(line.Quantity) {
			return ErrInvalid
		}
		lineTotal := line.Price * int64(line.Quantity)
		if order.Total > math.MaxInt64-lineTotal {
			return ErrInvalid
		}
		order.Total += lineTotal
	}
	return nil
}

func requestHash(customerID int64, lines []model.Line) string {
	hash := sha256.New()
	_, _ = fmt.Fprintf(hash, "%d|", customerID)
	for _, line := range lines {
		_, _ = fmt.Fprintf(hash, "%d:%d|", line.ProductID, line.Quantity)
	}
	return hex.EncodeToString(hash.Sum(nil))
}
