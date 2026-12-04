package products

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	ByID(ctx context.Context, id int64) (Product, error)
	Sell(ctx context.Context, tx pgx.Tx, productID int64, quantity int) (int64, int, error)
}

type Service struct {
	repository ProductRepository
}

func NewService(repository ProductRepository) *Service {
	return &Service{repository: repository}
}
