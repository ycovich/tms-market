//go:build integration

package test

import (
	"context"
	"testing"
	"time"

	productschema "market/services/products"
	"market/services/products/internal/model"
	productrepository "market/services/products/internal/repository"
	"market/shared/migration"
	sharedpostgres "market/shared/postgres"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestExpiredCleanupDoesNotReleaseReopenedReservation(t *testing.T) {
	container, err := tcpostgres.Run(t.Context(), "postgres:18-alpine",
		tcpostgres.WithDatabase("products"),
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
	require.NoError(t, migration.Apply(t.Context(), pool, productschema.DB))

	repository := productrepository.NewPostgres(pool)
	product := model.Product{Name: "Tea", Price: 500, Stock: 10}
	require.NoError(t, repository.Create(t.Context(), &product))
	reservation := model.Reservation{
		ID:          uuid.NewString(),
		Key:         "request-1",
		RequestHash: "hash",
		ExpiresAt:   time.Now().Add(-time.Minute),
		Status:      "pending",
		Lines:       []model.ReservationLine{{ProductID: product.ID, Quantity: 2}},
	}
	require.NoError(t, repository.Reserve(t.Context(), &reservation))
	_, err = repository.ReleaseExpired(t.Context(), reservation.ID)
	require.NoError(t, err)

	reservation.ExpiresAt = time.Now().Add(time.Minute)
	require.NoError(t, repository.Reopen(t.Context(), &reservation))

	productIDs, err := repository.ReleaseExpired(t.Context(), reservation.ID)
	require.NoError(t, err)
	require.Empty(t, productIDs)

	current, err := repository.ByID(t.Context(), product.ID)
	require.NoError(t, err)
	require.Equal(t, 8, current.Stock)
}
