package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	customersv1 "market/contracts/gen/customers/v1"
	ordersv1 "market/contracts/gen/orders/v1"
	productsv1 "market/contracts/gen/products/v1"
	orderschema "market/services/orders"
	"market/services/orders/internal/client"
	"market/services/orders/internal/repository"
	"market/services/orders/internal/service"
	ordergrpc "market/services/orders/internal/transport/grpc"
	"market/shared/grpchealth"
	"market/shared/logger"
	"market/shared/migration"
	"market/shared/postgres"

	grpcserver "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := grpchealth.Check(ctx, grpchealth.Loopback(envOr("ORDERS_GRPC_ADDR", ":9093"))); err != nil {
			os.Exit(1)
		}
		return
	}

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

	customerAddress := requiredEnv("CUSTOMERS_GRPC_URL")
	productAddress := requiredEnv("PRODUCTS_GRPC_URL")
	customersConnection, err := grpcserver.NewClient(customerAddress, grpcserver.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer customersConnection.Close()
	productsConnection, err := grpcserver.NewClient(productAddress, grpcserver.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer productsConnection.Close()

	orders := service.New(
		repository.NewPostgres(pool),
		client.NewCustomers(customersv1.NewCustomerServiceClient(customersConnection)),
		client.NewProducts(productsv1.NewProductServiceClient(productsConnection)),
	)

	listener, err := net.Listen("tcp", envOr("ORDERS_GRPC_ADDR", ":9093"))
	if err != nil {
		return err
	}
	defer listener.Close()

	server := grpcserver.NewServer()
	ordersv1.RegisterOrderServiceServer(server, ordergrpc.New(orders))
	grpchealth.Register(server, func(ctx context.Context) error {
		if err := pool.Ping(ctx); err != nil {
			return err
		}
		if err := grpchealth.Check(ctx, customerAddress); err != nil {
			return err
		}
		return grpchealth.Check(ctx, productAddress)
	})
	go func() {
		<-ctx.Done()
		server.GracefulStop()
	}()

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
