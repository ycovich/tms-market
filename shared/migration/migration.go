package migration

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const advisoryLockID = 7_349_201

func Apply(ctx context.Context, pool *pgxpool.Pool, migrations fs.FS) error {
	entries, err := fs.ReadDir(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })

	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err = tx.Exec(ctx, `select pg_advisory_xact_lock($1)`, advisoryLockID); err != nil {
			return fmt.Errorf("lock migrations: %w", err)
		}
		if _, err = tx.Exec(ctx, `
create table if not exists schema_migrations (
    version text primary key,
    checksum text not null,
    applied_at timestamptz not null default now()
)`); err != nil {
			return fmt.Errorf("create migration ledger: %w", err)
		}

		var applied int
		if err = tx.QueryRow(ctx, `select count(*) from schema_migrations`).Scan(&applied); err != nil {
			return fmt.Errorf("count migrations: %w", err)
		}
		allowBaseline := applied == 0
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
				continue
			}
			if err = applyFile(ctx, tx, migrations, entry.Name(), allowBaseline); err != nil {
				return err
			}
			allowBaseline = false
		}

		return nil
	})
}

func applyFile(ctx context.Context, tx pgx.Tx, migrations fs.FS, name string, allowBaseline bool) error {
	body, err := fs.ReadFile(migrations, "migrations/"+name)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", name, err)
	}
	checksumBytes := sha256.Sum256(body)
	checksum := hex.EncodeToString(checksumBytes[:])

	var stored string
	err = tx.QueryRow(ctx, `select checksum from schema_migrations where version = $1`, name).Scan(&stored)
	switch {
	case err == nil && stored == checksum:
		return nil
	case err == nil:
		return fmt.Errorf("migration %s checksum changed", name)
	case err != pgx.ErrNoRows:
		return fmt.Errorf("read migration ledger: %w", err)
	}

	if allowBaseline {
		if _, err = tx.Exec(ctx, `savepoint migration_baseline`); err != nil {
			return fmt.Errorf("create migration savepoint: %w", err)
		}
	}
	if _, err = tx.Exec(ctx, string(body)); err != nil {
		var postgresError *pgconn.PgError
		duplicateObject := errors.As(err, &postgresError) && (postgresError.Code == "42P07" || postgresError.Code == "42710")
		if !allowBaseline || !duplicateObject {
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
		if _, rollbackErr := tx.Exec(ctx, `rollback to savepoint migration_baseline`); rollbackErr != nil {
			return fmt.Errorf("restore migration transaction: %w", rollbackErr)
		}
	}
	if allowBaseline {
		if _, err = tx.Exec(ctx, `release savepoint migration_baseline`); err != nil {
			return fmt.Errorf("release migration savepoint: %w", err)
		}
	}
	if _, err = tx.Exec(ctx, `insert into schema_migrations (version, checksum) values ($1, $2)`, name, checksum); err != nil {
		return fmt.Errorf("record migration %s: %w", name, err)
	}

	return nil
}
