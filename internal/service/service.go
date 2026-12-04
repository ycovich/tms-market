package service

import (
	"context"
	"errors"

	"market/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidProduct  = errors.New("invalid product")
	ErrInvalidCustomer = errors.New("invalid customer")
	ErrInvalidOrder    = errors.New("invalid order")
)

type ProductRepository interface {
	CreateProduct(ctx context.Context, product *model.Product) error
	ProductByID(ctx context.Context, productID int64) (model.Product, error)
	SellProduct(ctx context.Context, tx pgx.Tx, productID int64, quantity int) (int64, error)
}

type CustomerRepository interface {
	CreateCustomer(ctx context.Context, customer *model.Customer) error
	CustomerExists(ctx context.Context, tx pgx.Tx, customerID int64) error
}

type OrderRepository interface {
	CreateOrder(ctx context.Context, tx pgx.Tx, order *model.Order) error
}

type Service struct {
	pool      *pgxpool.Pool
	products  ProductRepository
	customers CustomerRepository
	orders    OrderRepository
}

func New(pool *pgxpool.Pool, products ProductRepository, customers CustomerRepository, orders OrderRepository) *Service {
	return &Service{pool: pool, products: products, customers: customers, orders: orders}
}
