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
	"market/shared/grpchealth"
	"market/shared/logger"
	"market/shared/migration"
	"market/shared/postgres"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	grpcserver "google.golang.org/grpc"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := grpchealth.Check(ctx, grpchealth.Loopback(envOr("PRODUCTS_GRPC_ADDR", ":9092"))); err != nil {
			os.Exit(1)
		}
		return
	}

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

	redisClient, err := connectRedis(ctx, os.Getenv("PRODUCTS_REDIS_URL"), log)
	if err != nil {
		return err
	}
	if redisClient != nil {
		defer redisClient.Close()
	}

	mongoClient, err := mongo.Connect(options.Client().ApplyURI(requiredEnv("PRODUCTS_MONGO_URL")))
	if err != nil {
		return err
	}
	defer mongoClient.Disconnect(context.Background())

	reviews := repository.NewMongoReviews(mongoClient.Database(envOr("PRODUCTS_MONGO_DATABASE", "market")))
	if err = reviews.EnsureIndexes(ctx); err != nil {
		return err
	}
	products := service.New(
		repository.NewPostgres(pool),
		reviews,
		productcache.New(redisClient, cacheTTL()),
	)
	go releaseExpiredReservations(ctx, log, products)

	listener, err := net.Listen("tcp", envOr("PRODUCTS_GRPC_ADDR", ":9092"))
	if err != nil {
		return err
	}
	defer listener.Close()

	server := grpcserver.NewServer()
	productsv1.RegisterProductServiceServer(server, productgrpc.New(products))
	grpchealth.Register(server, func(ctx context.Context) error {
		if err := pool.Ping(ctx); err != nil {
			return err
		}
		if err := mongoClient.Ping(ctx, readpref.Primary()); err != nil {
			return err
		}
		return nil
	})
	go func() {
		<-ctx.Done()
		server.GracefulStop()
	}()

	log.Info("products listening", "addr", listener.Addr().String())
	return server.Serve(listener)
}

func connectRedis(ctx context.Context, url string, log *slog.Logger) (*redis.Client, error) {
	if url == "" {
		return nil, nil
	}
	redisOptions, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	client := redis.NewClient(redisOptions)
	if err = client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		log.Warn("redis unavailable, cache disabled", "err", err)
		return nil, nil
	}
	return client, nil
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

func releaseExpiredReservations(ctx context.Context, log *slog.Logger, products *service.Service) {
	ticker := time.NewTicker(cleanupInterval())
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := products.ReleaseExpired(ctx); err != nil {
				log.Warn("release expired reservations", "err", err)
			}
		}
	}
}

func cleanupInterval() time.Duration {
	interval, err := time.ParseDuration(envOr("PRODUCTS_RESERVATION_CLEANUP_INTERVAL", "1m"))
	if err != nil || interval <= 0 {
		return time.Minute
	}
	return interval
}
