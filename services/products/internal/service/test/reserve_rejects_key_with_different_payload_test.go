package test

import (
	"testing"

	"market/services/products/internal/model"
	productservice "market/services/products/internal/service"

	"github.com/stretchr/testify/require"
)

func TestReserveRejectsKeyWithDifferentPayload(t *testing.T) {
	products := &productsFake{}
	service := productservice.New(products, reviewsFake{}, &cacheFake{})
	_, err := service.Reserve(t.Context(), "request-1", []model.ReservationLine{{ProductID: 1, Quantity: 1}})
	require.NoError(t, err)

	_, err = service.Reserve(t.Context(), "request-1", []model.ReservationLine{{ProductID: 1, Quantity: 2}})

	require.ErrorIs(t, err, productservice.ErrConflict)
}
