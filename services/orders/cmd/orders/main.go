package main

import (
	"context"
	grpcserver "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log/slog"
	customersv1 "market/contracts/gen/customers/v1"
	ordersv1 "market/contracts/gen/orders/v1"
	productsv1 "market/contracts/gen/products/v1"
	orderschema "market/services/orders"
	"market/services/orders/internal/client"
	"market/services/orders/internal/repository"
	"market/services/orders/internal/service"
	ordergrpc "market/services/orders/internal/transport/grpc"
	"market/shared/logger"
	"market/shared/migration"
	"market/shared/postgres"
	"net"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	log := logger.New(os.Stdout, "orders")
	if err := run(log); err != nil {
		log.Error("orders stopped", "err", err)
		os.Exit(1)
	}
}
func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := postgres.Connect(ctx, requiredEnv("ORDERS_DB_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	if err = migration.Apply(ctx, pool, orderschema.DB); err != nil {
		return err
	}
	customersConnection, err := grpcserver.NewClient(requiredEnv("CUSTOMERS_GRPC_URL"), grpcserver.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer customersConnection.Close()
	productsConnection, err := grpcserver.NewClient(requiredEnv("PRODUCTS_GRPC_URL"), grpcserver.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer productsConnection.Close()
	orders := service.New(repository.NewPostgres(pool), client.NewCustomers(customersv1.NewCustomerServiceClient(customersConnection)), client.NewProducts(productsv1.NewProductServiceClient(productsConnection)))
	listener, err := net.Listen("tcp", envOr("ORDERS_GRPC_ADDR", ":9093"))
	if err != nil {
		return err
	}
	defer listener.Close()
	server := grpcserver.NewServer()
	ordersv1.RegisterOrderServiceServer(server, ordergrpc.New(orders))
	go func() { <-ctx.Done(); server.GracefulStop() }()
	log.Info("orders listening", "addr", listener.Addr().String())
	return server.Serve(listener)
}
func requiredEnv(name string) string {
	value := os.Getenv(name)
	if value == "" {
		panic(name + " is required")
	}
	return value
}
func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
