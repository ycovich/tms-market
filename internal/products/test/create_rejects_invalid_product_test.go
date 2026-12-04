package test

import (
	"testing"

	"market/internal/products"

	"github.com/stretchr/testify/require"
)

func TestCreateRejectsInvalidProduct(t *testing.T) {
	service := products.NewService(productRepositoryFake{})

	err := service.Create(t.Context(), &products.Product{Price: 100})

	require.ErrorIs(t, err, products.ErrInvalid)
}
