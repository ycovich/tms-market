package service

import (
	"context"
	"strings"
	"time"

	"market/services/products/internal/model"

	"github.com/google/uuid"
)

func (s *Service) AddReview(
	ctx context.Context,
	productID int64,
	author string,
	rating int,
	comment string,
) (model.Review, error) {
	if productID <= 0 || strings.TrimSpace(author) == "" || rating < 1 || rating > 5 {
		return model.Review{}, ErrInvalid
	}
	if _, err := s.products.ByID(ctx, productID); err != nil {
		return model.Review{}, err
	}

	review := model.Review{
		ID:        uuid.NewString(),
		ProductID: productID,
		Author:    strings.TrimSpace(author),
		Rating:    rating,
		Comment:   strings.TrimSpace(comment),
		CreatedAt: time.Now().UTC(),
	}
	if err := s.reviews.Create(ctx, review); err != nil {
		return model.Review{}, err
	}

	return review, nil
}
