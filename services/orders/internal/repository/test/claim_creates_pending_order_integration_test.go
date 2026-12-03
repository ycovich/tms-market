//go:build integration

package test

import (
	"context"
	"testing"

	orderschema "market/services/orders"
	"market/services/orders/internal/model"
	orderrepository "market/services/orders/internal/repository"
	"market/shared/migration"
	sharedpostgres "market/shared/postgres"

	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestClaimCreatesPendingOrderBeforeTotalIsKnown(t *testing.T) {
	container, err := tcpostgres.Run(t.Context(), "postgres:18-alpine",
		tcpostgres.WithDatabase("orders"),
		tcpostgres.WithUsername("market"),
		tcpostgres.WithPassword("market"),
		tcpostgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, container.Terminate(context.Background())) })

	url, err := container.ConnectionString(t.Context(), "sslmode=disable")
	require.NoError(t, err)
	pool, err := sharedpostgres.Connect(t.Context(), url)
	require.NoError(t, err)
	defer pool.Close()
	require.NoError(t, migration.Apply(t.Context(), pool, orderschema.DB))

	repository := orderrepository.NewPostgres(pool)
	order := model.Order{
		CustomerID:  7,
		Key:         "request-1",
		RequestHash: "hash",
		Lines:       []model.Line{{ProductID: 3, Quantity: 2}},
	}

	claimed, err := repository.Claim(t.Context(), &order)

	require.NoError(t, err)
	require.True(t, claimed)
	require.Positive(t, order.ID)
	require.Equal(t, "pending", order.Status)
}
