//go:build integration

package test

import (
	"context"
	"testing"
	"testing/fstest"

	"market/shared/migration"
	sharedpostgres "market/shared/postgres"

	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestApplyAdoptsExistingSchema(t *testing.T) {
	container, err := tcpostgres.Run(t.Context(), "postgres:18-alpine",
		tcpostgres.WithDatabase("market"),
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

	_, err = pool.Exec(t.Context(), `create table orders (id bigint primary key)`)
	require.NoError(t, err)

	migrations := fstest.MapFS{
		"migrations/001_init.sql":    {Data: []byte(`create table orders (id bigint primary key)`)},
		"migrations/002_upgrade.sql": {Data: []byte(`alter table orders add column status text`)},
	}
	require.NoError(t, migration.Apply(t.Context(), pool, migrations))

	var exists bool
	require.NoError(t, pool.QueryRow(t.Context(), `
select exists (
    select 1 from information_schema.columns
    where table_name = 'orders' and column_name = 'status'
)`).Scan(&exists))
	require.True(t, exists)
}
