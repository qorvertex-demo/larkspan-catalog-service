// Command catalog-service serves the product catalogue over gRPC (for the
// storefront BFF and order-service) and a small HTTP API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/qorvertex-demo/larkspan-catalog-service/internal/catalog"
	"github.com/qorvertex-demo/larkspan-catalog-service/internal/events"
	"github.com/qorvertex-demo/larkspan-catalog-service/internal/grpcserver"
	"github.com/qorvertex-demo/larkspan-catalog-service/internal/httpapi"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{})
	if err != nil {
		log.Error("database", "err", err)
		os.Exit(1)
	}
	publisher := events.NewKafkaPublisher(strings.Split(env("KAFKA_BROKERS", "kafka:9092"), ",")...)
	defer publisher.Close()

	svc := &catalog.Service{
		Store:     &catalog.GormStore{DB: db},
		Cache:     &catalog.RedisCache{Client: redis.NewClient(&redis.Options{Addr: env("REDIS_ADDR", "redis:6379")}), TTL: 5 * time.Minute},
		Publisher: publisher,
	}

	grpcSrv := grpc.NewServer()
	grpcserver.Register(grpcSrv, svc)
	lis, err := net.Listen("tcp", env("GRPC_ADDR", ":9090"))
	if err != nil {
		log.Error("grpc listen", "err", err)
		os.Exit(1)
	}
	go func() {
		if err := grpcSrv.Serve(lis); err != nil {
			log.Error("grpc serve", "err", err)
		}
	}()

	httpSrv := &http.Server{Addr: env("HTTP_ADDR", ":8080"), Handler: httpapi.NewRouter(svc), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http serve", "err", err)
		}
	}()
	log.Info("catalog-service started")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdown)
	grpcSrv.GracefulStop()
}
