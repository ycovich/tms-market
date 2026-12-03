package test

import (
	"testing"

	"market/services/orders/internal/model"
	orderservice "market/services/orders/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateUsesReservationPrices(t *testing.T) {
	repository := &repositoryFake{}
	products := &productsFake{}
	service := orderservice.New(repository, customersFake{}, products)

	order, err := service.Create(t.Context(), 7, "request-1", []model.Line{{ProductID: 3, Quantity: 2}})

	require.NoError(t, err)
	assert.Equal(t, int64(1000), order.Total)
	assert.Equal(t, "created", order.Status)
	assert.Equal(t, "reservation-1", order.ReservationID)
}
