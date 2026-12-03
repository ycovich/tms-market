package test

import (
	"context"

	"market/services/customers/internal/model"
)

type repositoryFake struct {
	customer model.Customer
}

func (f *repositoryFake) Create(_ context.Context, customer *model.Customer) error {
	customer.ID = 1
	f.customer = *customer
	return nil
}

func (f *repositoryFake) ByID(context.Context, int64) (model.Customer, error) {
	return f.customer, nil
}
