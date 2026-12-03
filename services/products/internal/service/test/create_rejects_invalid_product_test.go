package test

import (
	"testing"

	productservice "market/services/products/internal/service"

	"github.com/stretchr/testify/require"
)

func TestCreateRejectsInvalidProduct(t *testing.T) {
	service := productservice.New(&productsFake{}, reviewsFake{}, &cacheFake{})

	_, err := service.Create(t.Context(), "", 100, 1)

	require.ErrorIs(t, err, productservice.ErrInvalid)
}
