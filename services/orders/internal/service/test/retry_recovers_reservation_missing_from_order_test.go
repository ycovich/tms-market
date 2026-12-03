package test

import (
	"errors"
	"testing"

	"market/services/orders/internal/model"
	orderservice "market/services/orders/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRetryRecoversReservationMissingFromOrder(t *testing.T) {
	lines := []model.Line{{ProductID: 3, Quantity: 2}}
	repository := &repositoryFake{}
	products := &productsFake{reserveErr: errors.New("connection lost")}
	service := orderservice.New(repository, customersFake{}, products)

	_, err := service.Create(t.Context(), 7, "request-1", lines)
	require.Error(t, err)
	products.reserveErr = nil

	order, err := service.Create(t.Context(), 7, "request-1", lines)

	require.NoError(t, err)
	assert.Equal(t, "created", order.Status)
	assert.Equal(t, 2, products.reserveCalls)
}
