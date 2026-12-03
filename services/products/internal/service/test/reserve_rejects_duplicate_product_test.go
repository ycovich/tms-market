package test

import (
	"testing"

	"market/services/products/internal/model"
	productservice "market/services/products/internal/service"

	"github.com/stretchr/testify/require"
)

func TestReserveRejectsDuplicateProduct(t *testing.T) {
	service := productservice.New(&productsFake{}, reviewsFake{}, &cacheFake{})

	_, err := service.Reserve(t.Context(), "request-1", []model.ReservationLine{
		{ProductID: 1, Quantity: 1},
		{ProductID: 1, Quantity: 2},
	})

	require.ErrorIs(t, err, productservice.ErrInvalid)
}
