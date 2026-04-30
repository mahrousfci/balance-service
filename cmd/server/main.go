package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/balance-service/internal/handler"
	"github.com/balance-service/internal/repository"
	"github.com/balance-service/internal/service"
)

func main() {
	ctx := context.Background()

	dsn := getEnv("DATABASE_URL",
		"postgres://balance:balance@localhost:5432/balance?sslmode=disable")

	pool, err := connectWithRetry(ctx, dsn, 10, 2*time.Second)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	if err := runMigrations(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	repo := repository.New(pool)
	svc := service.New(repo)
	h := handler.New(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	})

	addr := ":" + getEnv("PORT", "8080")
	log.Printf("listening on %s", addr)

	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func connectWithRetry(ctx context.Context, dsn string, attempts int, delay time.Duration) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse dsn: %w", err)
	}
	cfg.MaxConns = 50
	cfg.MinConns = 5

	for i := 0; i < attempts; i++ {
		pool, err := pgxpool.NewWithConfig(ctx, cfg)
		if err == nil {
			if err = pool.Ping(ctx); err == nil {
				log.Printf("connected to postgres (attempt %d)", i+1)
				return pool, nil
			}
			pool.Close()
		}
		log.Printf("waiting for postgres... attempt %d/%d: %v", i+1, attempts, err)
		time.Sleep(delay)
	}
	return nil, fmt.Errorf("could not connect after %d attempts", attempts)
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	data, err := os.ReadFile("/app/migrations/001_init.sql")
	if err != nil {
		// Try local path for dev.
		data, err = os.ReadFile("migrations/001_init.sql")
		if err != nil {
			return fmt.Errorf("read migration: %w", err)
		}
	}
	_, err = pool.Exec(ctx, string(data))
	if err != nil {
		return fmt.Errorf("exec migration: %w", err)
	}
	log.Println("migrations applied")
	return nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
