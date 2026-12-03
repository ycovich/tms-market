package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	productsv1 "market/contracts/gen/products/v1"
	productschema "market/services/products"
	productcache "market/services/products/internal/cache"
	"market/services/products/internal/repository"
	"market/services/products/internal/service"
	productgrpc "market/services/products/internal/transport/grpc"
	"market/shared/logger"
	"market/shared/migration"
	"market/shared/postgres"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	grpcserver "google.golang.org/grpc"
)

func main() {
	log := logger.New(os.Stdout, "products")
	if err := run(log); err != nil {
		log.Error("products stopped", "err", err)
		os.Exit(1)
	}
}
func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := postgres.Connect(ctx, requiredEnv("PRODUCTS_DB_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	if err = migration.Apply(ctx, pool, productschema.DB); err != nil {
		return err
	}
	var redisClient *redis.Client
	if url := os.Getenv("PRODUCTS_REDIS_URL"); url != "" {
		opts, parseErr := redis.ParseURL(url)
		if parseErr != nil {
			return parseErr
		}
		redisClient = redis.NewClient(opts)
		if err = redisClient.Ping(ctx).Err(); err != nil {
			return err
		}
		defer redisClient.Close()
	}
	mongoClient, err := mongo.Connect(options.Client().ApplyURI(requiredEnv("PRODUCTS_MONGO_URL")))
	if err != nil {
		return err
	}
	defer mongoClient.Disconnect(context.Background())
	products := service.New(repository.NewPostgres(pool), repository.NewMongoReviews(mongoClient.Database(envOr("PRODUCTS_MONGO_DATABASE", "market"))), productcache.New(redisClient, cacheTTL()))
	listener, err := net.Listen("tcp", envOr("PRODUCTS_GRPC_ADDR", ":9092"))
	if err != nil {
		return err
	}
	defer listener.Close()
	server := grpcserver.NewServer()
	productsv1.RegisterProductServiceServer(server, productgrpc.New(products))
	go func() { <-ctx.Done(); server.GracefulStop() }()
	log.Info("products listening", "addr", listener.Addr().String())
	return server.Serve(listener)
}
func cacheTTL() time.Duration {
	ttl, err := time.ParseDuration(envOr("PRODUCTS_CACHE_TTL", "1m"))
	if err != nil || ttl <= 0 {
		return time.Minute
	}
	return ttl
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
