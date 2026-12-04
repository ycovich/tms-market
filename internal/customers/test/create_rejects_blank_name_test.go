package test

import (
	"testing"

	"market/internal/customers"

	"github.com/stretchr/testify/require"
)

func TestCreateRejectsBlankName(t *testing.T) {
	service := customers.NewService(customerRepositoryFake{})

	err := service.Create(t.Context(), &customers.Customer{})

	require.ErrorIs(t, err, customers.ErrInvalid)
}
