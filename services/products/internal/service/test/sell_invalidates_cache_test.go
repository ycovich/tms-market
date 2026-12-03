package test

import (
	"testing"

	productservice "market/services/products/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSellInvalidatesCache(t *testing.T) {
	products := &productsFake{}
	cache := &cacheFake{}
	service := productservice.New(products, reviewsFake{}, cache)

	sale, err := service.Sell(t.Context(), 7, 2)

	require.NoError(t, err)
	assert.True(t, products.sold)
	assert.True(t, cache.deleted)
	assert.Equal(t, int64(500), sale.Price)
}
