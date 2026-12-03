package test

import (
	"testing"

	"market/services/orders/internal/model"
	orderservice "market/services/orders/internal/service"

	"github.com/stretchr/testify/require"
)

func TestCreateRejectsOverflowingTotal(t *testing.T) {
	service := orderservice.New(&repositoryFake{}, customersFake{}, expensiveProductsFake{})

	_, err := service.Create(t.Context(), 7, "request-1", []model.Line{{ProductID: 3, Quantity: 2}})

	require.ErrorIs(t, err, orderservice.ErrInvalid)
}
