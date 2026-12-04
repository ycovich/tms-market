package products

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func (s *Service) Sell(ctx context.Context, tx pgx.Tx, productID int64, quantity int) (int64, int, error) {
	if productID <= 0 || quantity <= 0 {
		return 0, 0, ErrInvalid
	}

	return s.repository.Sell(ctx, tx, productID, quantity)
}
