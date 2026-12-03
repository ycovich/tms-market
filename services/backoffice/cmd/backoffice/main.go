package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"market/services/backoffice/internal/client"
	"market/services/backoffice/internal/transport"
	"market/shared/grpchealth"
	"market/shared/logger"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if err := checkHTTP(envOr("BACKOFFICE_HTTP_ADDR", ":8081")); err != nil {
			os.Exit(1)
		}
		return
	}

	log := logger.New(os.Stdout, "backoffice")
	if err := run(log); err != nil {
		log.Error("backoffice stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	customerAddress := requiredEnv("CUSTOMERS_GRPC_URL")
	productAddress := requiredEnv("PRODUCTS_GRPC_URL")
	orderAddress := requiredEnv("ORDERS_GRPC_URL")

	customers, err := connect(customerAddress)
	if err != nil {
		return err
	}
	defer customers.Close()
	products, err := connect(productAddress)
	if err != nil {
		return err
	}
	defer products.Close()
	orders, err := connect(orderAddress)
	if err != nil {
		return err
	}
	defer orders.Close()

	ready := func(ctx context.Context) error {
		for _, address := range []string{customerAddress, productAddress, orderAddress} {
			if err := grpchealth.Check(ctx, address); err != nil {
				return err
			}
		}
		return nil
	}

	server := &http.Server{
		Addr: envOr("BACKOFFICE_HTTP_ADDR", ":8081"),
		Handler: transport.New(
			client.NewCustomers(customers),
			client.NewProducts(products),
			client.NewOrders(orders),
			ready,
		),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	log.Info("backoffice listening", "addr", server.Addr)
	err = server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func connect(address string) (*grpc.ClientConn, error) {
	return grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
}

func checkHTTP(address string) error {
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 3 * time.Second}
	response, err := client.Get("http://127.0.0.1:" + port + "/readyz")
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return errors.New("backoffice is not ready")
	}
	return nil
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
