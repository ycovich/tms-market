package test

import (
	"errors"
	"testing"

	"market/services/orders/internal/model"
	orderservice "market/services/orders/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRetryResumesAfterAmbiguousConfirmation(t *testing.T) {
	repository := &repositoryFake{}
	products := &productsFake{confirmErr: errors.New("connection lost")}
	service := orderservice.New(repository, customersFake{}, products)
	lines := []model.Line{{ProductID: 3, Quantity: 2}}

	_, err := service.Create(t.Context(), 7, "request-1", lines)
	require.ErrorIs(t, err, orderservice.ErrInProgress)
	products.confirmErr = nil

	order, err := service.Create(t.Context(), 7, "request-1", lines)

	require.NoError(t, err)
	assert.Equal(t, "created", order.Status)
	assert.Equal(t, 1, products.reserveCalls)
}
