package customers

import "context"

type CustomerRepository interface {
	Create(ctx context.Context, customer *Customer) error
}

type Service struct {
	repository CustomerRepository
}

func NewService(repository CustomerRepository) *Service {
	return &Service{repository: repository}
}
