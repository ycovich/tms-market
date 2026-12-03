package service

import (
	"context"
	"errors"

	"market/services/customers/internal/model"
)

var ErrInvalid = errors.New("invalid customer")

type Repository interface {
	Create(ctx context.Context, customer *model.Customer) error
	ByID(ctx context.Context, customerID int64) (model.Customer, error)
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}
