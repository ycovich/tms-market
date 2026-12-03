package test

import (
	"context"

	"market/services/orders/internal/model"

	"github.com/jackc/pgx/v5"
)

type repositoryFake struct {
	created model.Order
}

func (f *repositoryFake) Create(_ context.Context, order *model.Order) error {
	order.ID = 10
	f.created = *order
	return nil
}

func (f *repositoryFake) SetStatus(_ context.Context, _ int64, status string) error {
	f.created.Status = status
	return nil
}

func (f *repositoryFake) ByID(context.Context, int64) (model.Order, error) {
	return f.created, nil
}

func (f *repositoryFake) ByKey(context.Context, string) (model.Order, error) {
	return model.Order{}, pgx.ErrNoRows
}

type customersFake struct{}

func (customersFake) Exists(context.Context, int64) error {
	return nil
}

type productsFake struct{}

func (productsFake) Reserve(_ context.Context, _ string, lines []model.Line) (model.Reservation, error) {
	reserved := append([]model.Line(nil), lines...)
	for index := range reserved {
		reserved[index].Price = 500
	}
	return model.Reservation{ID: "reservation-1", Lines: reserved}, nil
}

func (productsFake) Confirm(context.Context, string) error {
	return nil
}

func (productsFake) Release(context.Context, string) error {
	return nil
}
