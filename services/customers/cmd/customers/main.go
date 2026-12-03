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
	customerschema "market/services/customers"
	"market/services/customers/internal/repository"
	"market/services/customers/internal/service"
	customergrpc "market/services/customers/internal/transport/grpc"
	"market/shared/grpchealth"
	"market/shared/logger"
	"market/shared/migration"
	"market/shared/postgres"

	grpcserver "google.golang.org/grpc"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := grpchealth.Check(ctx, grpchealth.Loopback(envOr("CUSTOMERS_GRPC_ADDR", ":9091"))); err != nil {
			os.Exit(1)
		}
		return
	}

	log := logger.New(os.Stdout, "customers")
	if err := run(log); err != nil {
		log.Error("customers stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Connect(ctx, requiredEnv("CUSTOMERS_DB_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()

	if err = migration.Apply(ctx, pool, customerschema.DB); err != nil {
		return err
	}

	listener, err := net.Listen("tcp", envOr("CUSTOMERS_GRPC_ADDR", ":9091"))
	if err != nil {
		return err
	}
	defer listener.Close()

	server := grpcserver.NewServer()
	customersv1.RegisterCustomerServiceServer(server, customergrpc.New(service.New(repository.NewPostgres(pool))))
	grpchealth.Register(server, pool.Ping)

	go func() {
		<-ctx.Done()
		server.GracefulStop()
	}()

	log.Info("customers listening", "addr", listener.Addr().String())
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
