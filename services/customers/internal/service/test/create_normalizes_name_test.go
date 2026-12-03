package test

import (
	"testing"

	customerservice "market/services/customers/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateNormalizesName(t *testing.T) {
	repository := &repositoryFake{}
	service := customerservice.New(repository)

	customer, err := service.Create(t.Context(), "  Анна  ")

	require.NoError(t, err)
	assert.Equal(t, int64(1), customer.ID)
	assert.Equal(t, "Анна", customer.Name)
}
