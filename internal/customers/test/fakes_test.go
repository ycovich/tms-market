package test

import (
	"context"

	"market/internal/customers"
)

type customerRepositoryFake struct{}

func (customerRepositoryFake) Create(context.Context, *customers.Customer) error {
	return nil
}
