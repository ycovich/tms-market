package orders

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Catalog interface {
	Sell(ctx context.Context, tx pgx.Tx, productID int64, quantity int) (int64, int, error)
}

type Buyers interface {
	Exists(ctx context.Context, tx pgx.Tx, customerID int64) error
}

type Service struct {
	pool       *pgxpool.Pool
	repository Repository
	catalog    Catalog
	buyers     Buyers
}

func NewService(pool *pgxpool.Pool, repository Repository, catalog Catalog, buyers Buyers) *Service {
	return &Service{pool: pool, repository: repository, catalog: catalog, buyers: buyers}
}

var ErrInvalid = fmt.Errorf("invalid order")
