package test

import (
	"testing"

	"market/services/orders/internal/model"
	orderservice "market/services/orders/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateReturnsStoredOrderOnRetry(t *testing.T) {
	repository := &repositoryFake{}
	service := orderservice.New(repository, customersFake{}, &productsFake{})
	first, err := service.Create(t.Context(), 7, "request-1", []model.Line{{ProductID: 3, Quantity: 2}})
	require.NoError(t, err)

	second, err := service.Create(t.Context(), 7, "request-1", []model.Line{{ProductID: 3, Quantity: 2}})

	require.NoError(t, err)
	assert.Equal(t, first.ID, second.ID)
	assert.Equal(t, "created", second.Status)
}
