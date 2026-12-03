package test

import (
	"testing"

	"market/services/orders/internal/model"
	orderservice "market/services/orders/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRetryReopensExpiredReservation(t *testing.T) {
	lines := []model.Line{{ProductID: 3, Quantity: 2}}
	repository := &repositoryFake{}
	products := &expiredProductsFake{}
	service := orderservice.New(repository, customersFake{}, products)

	_, err := service.Create(t.Context(), 7, "request-1", lines)
	require.ErrorIs(t, err, orderservice.ErrInProgress)

	order, err := service.Create(t.Context(), 7, "request-1", lines)

	require.NoError(t, err)
	assert.Equal(t, "created", order.Status)
	assert.Equal(t, 3, products.confirmCalls)
	assert.Equal(t, 2, products.reserveCalls)
}
