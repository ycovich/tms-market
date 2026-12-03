package test

import (
	"context"
	"errors"
	"math"

	"market/services/orders/internal/model"
)

type repositoryFake struct {
	order   model.Order
	claimed bool
}

func (f *repositoryFake) Claim(_ context.Context, order *model.Order) (bool, error) {
	if !f.claimed {
		order.ID = 10
		order.Status = "pending"
		f.order = *order
		f.claimed = true
		return true, nil
	}
	*order = f.order
	return false, nil
}

func (f *repositoryFake) AttachReservation(_ context.Context, order *model.Order) error {
	f.order = *order
	return nil
}

func (f *repositoryFake) SetStatus(_ context.Context, _ int64, status string) error {
	f.order.Status = status
	return nil
}

func (f *repositoryFake) ByID(context.Context, int64) (model.Order, error) {
	return f.order, nil
}

type customersFake struct{}

func (customersFake) Exists(context.Context, int64) error {
	return nil
}

type productsFake struct {
	confirmErr   error
	reserveErr   error
	reserveCalls int
}

func (f *productsFake) Reserve(_ context.Context, _ string, lines []model.Line) (model.Reservation, error) {
	f.reserveCalls++
	if f.reserveErr != nil {
		return model.Reservation{}, f.reserveErr
	}
	reserved := append([]model.Line(nil), lines...)
	for index := range reserved {
		reserved[index].Price = 500
	}
	return model.Reservation{ID: "reservation-1", Lines: reserved}, nil
}

func (f *productsFake) Confirm(context.Context, string) error {
	return f.confirmErr
}

type expiredProductsFake struct {
	productsFake
	confirmCalls int
}

func (f *expiredProductsFake) Confirm(context.Context, string) error {
	f.confirmCalls++
	switch f.confirmCalls {
	case 1:
		return errors.New("connection lost")
	case 2:
		return model.ErrReservationExpired
	default:
		return nil
	}
}

type expensiveProductsFake struct{}

func (expensiveProductsFake) Reserve(_ context.Context, _ string, lines []model.Line) (model.Reservation, error) {
	reserved := append([]model.Line(nil), lines...)
	reserved[0].Price = math.MaxInt64
	return model.Reservation{ID: "reservation-1", Lines: reserved}, nil
}

func (expensiveProductsFake) Confirm(context.Context, string) error {
	return nil
}
