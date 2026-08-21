package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/sambennett04/students/internal/env"
)

func main() {
	// create a context with a ten second cancellation policy
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	//schedule cancel() to run when the surounding function returns
	defer cancel()

	//configuration
	//load secrets from .env into environment
	godotenv.Load()

	//Load configuration from environment variables, with defaults.
	//Eventually address should be configurable from env
	cfg := config{
		addr: ":8080",
		db: dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING", "host=localhost user=postgres password=postgres dbname=course_registration sslmode=disable"),
		},
	}

	//initialilze structured logging
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	//database
	//create connection pool configuration
	pool, err := pgxpool.New(ctx, cfg.db.dsn)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}

	//force pool to acquire a conneciton and communicate with PGSQL to verify db availability
	if err := pool.Ping(ctx); err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}

	//close pool on return
	defer pool.Close()

	logger.Info("connected to database")

	// Initialize the application with its configuration and database pool.
	api := &application{
		config: cfg,
		db:     pool,
	}

	// buld and mount top level http handler (Chi Router) and start api server
	if err := api.run(api.mount()); err != nil {
		slog.Error("server failed to start", "error", err)
		os.Exit(1)
	}
}
