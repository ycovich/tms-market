package test

import (
	"errors"
	"testing"

	"market/internal/model"
	marketservice "market/internal/service"
)

func TestCreateCustomerRejectsBlankName(t *testing.T) {
	market := marketservice.New(productRepositoryFake{}, customerRepositoryFake{})

	err := market.CreateCustomer(t.Context(), &model.Customer{})

	if !errors.Is(err, marketservice.ErrInvalidCustomer) {
		t.Fatalf("expected invalid customer error, got %v", err)
	}
}
