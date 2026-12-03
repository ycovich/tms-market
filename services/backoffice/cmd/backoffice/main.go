package main

import (
	"context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log/slog"
	"market/services/backoffice/internal/client"
	"market/services/backoffice/internal/transport"
	"market/shared/logger"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	log := logger.New(os.Stdout, "backoffice")
	if err := run(log); err != nil {
		log.Error("backoffice stopped", "err", err)
		os.Exit(1)
	}
}
func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	customers, err := grpc.NewClient(requiredEnv("CUSTOMERS_GRPC_URL"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer customers.Close()
	products, err := grpc.NewClient(requiredEnv("PRODUCTS_GRPC_URL"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer products.Close()
	orders, err := grpc.NewClient(requiredEnv("ORDERS_GRPC_URL"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer orders.Close()
	server := &http.Server{Addr: envOr("BACKOFFICE_HTTP_ADDR", ":8081"), Handler: transport.New(client.NewCustomers(customers), client.NewProducts(products), client.NewOrders(orders)), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()
	log.Info("backoffice listening", "addr", server.Addr)
	return server.ListenAndServe()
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
