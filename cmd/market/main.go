package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"market/internal/customers"
	"market/internal/httpapi"
	"market/internal/orders"
	"market/internal/products"
	"market/internal/store"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	databaseURL := os.Getenv("DB_URL")
	if databaseURL == "" {
		return fmt.Errorf("DB_URL is required")
	}

	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = ":8080"
	}

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	if err = pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}
	if err = store.Migrate(ctx, pool); err != nil {
		return err
	}

	productService := products.NewService(products.NewRepository(pool))
	customerService := customers.NewService(customers.NewRepository(pool))
	orderService := orders.NewService(pool, orders.NewRepository(), productService, customers.NewRepository(pool))

	server := &http.Server{
		Addr:              address,
		Handler:           httpapi.New(productService, customerService, orderService),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	serveError := make(chan error, 1)
	go func() {
		slog.Info("market listening", "addr", address)
		serveError <- server.ListenAndServe()
	}()

	select {
	case err = <-serveError:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	shutdownContext, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()

	return server.Shutdown(shutdownContext)
}
