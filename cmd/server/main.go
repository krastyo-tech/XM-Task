package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xm-company-service/internal/auth"
	"github.com/xm-company-service/internal/config"
	"github.com/xm-company-service/internal/handler"
	"github.com/xm-company-service/internal/kafka"
	"github.com/xm-company-service/internal/repository"
	"github.com/xm-company-service/internal/service"
)

func main() {
	configPath := flag.String("config", "", "path to config file (optional)")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("loading config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.Database.DSN())
	if err != nil {
		log.Fatalf("connecting to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("pinging database: %v", err)
	}
	log.Println("connected to database")

	repo := repository.NewPostgresRepository(pool)
	if err := repo.Migrate(ctx); err != nil {
		log.Fatalf("running migrations: %v", err)
	}
	log.Println("migrations complete")

	var producer kafka.Producer
	if cfg.Kafka.Enabled {
		kp := kafka.NewKafkaProducer(cfg.Kafka.Brokers, cfg.Kafka.Topic)
		defer kp.Close()
		producer = kp
		log.Println("kafka producer initialized")
	} else {
		producer = kafka.NewNoopProducer()
		log.Println("kafka disabled, using noop producer")
	}

	jwtManager := auth.NewJWTManager(cfg.JWT.Secret)
	companySvc := service.NewCompanyService(repo, producer)
	companyHandler := handler.NewCompanyHandler(companySvc)
	authHandler := handler.NewAuthHandler(jwtManager)
	router := handler.NewRouter(companyHandler, authHandler, jwtManager)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("server starting on port %d", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown error: %v", err)
	}
	log.Println("server stopped")
}
