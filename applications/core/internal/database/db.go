package database

import (
	"context"
	"log"
	"net/url"
	"os"
	"time"

	"berryfresh/core/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	Pool *pgxpool.Pool
}

// ConnectConfigured selects a single database for this process. Only local
// development may fall back after a failed Neon connection.
func ConnectConfigured(ctx context.Context, cfg *config.Config) (*Database, error) {
	db, err := Connect(ctx, cfg.DatabaseURL)
	if err != nil || db.IsConnected() || cfg.AppEnv != "development" || cfg.DBProvider != "neon" {
		return db, err
	}
	fallback := os.Getenv("LOCAL_DATABASE_URL")
	target, err := url.Parse(fallback)
	if err != nil || target.Hostname() != "127.0.0.1" || target.Port() != "1000" {
		return db, nil
	}
	log.Print("[Database] Neon unavailable. Using local PostgreSQL on port 1000.")
	cfg.DatabaseURL, cfg.DBProvider = fallback, "local"
	return Connect(ctx, fallback)
}

func Connect(ctx context.Context, databaseURL string) (*Database, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}

	config.MaxConns = 25
	config.MinConns = 5
	config.MaxConnIdleTime = 15 * time.Minute

	poolCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(poolCtx, config)
	if err != nil {
		log.Printf("[Database] Notice: PostgreSQL connection could not be established (%v). Running with mock readiness.", err)
		return &Database{Pool: nil}, nil
	}

	if err := pool.Ping(poolCtx); err != nil {
		pool.Close()
		log.Printf("[Database] Notice: PostgreSQL ping timed out (%v). Running with mock readiness.", err)
		return &Database{Pool: nil}, nil
	}

	log.Println("[Database] Successfully connected to PostgreSQL")

	// Run pending migrations automatically
	if err := RunMigrations(ctx, pool); err != nil {
		log.Printf("[Database] Warning: Migration runner returned: %v", err)
	}

	return &Database{Pool: pool}, nil
}

func (d *Database) IsConnected() bool {
	return d != nil && d.Pool != nil
}

func (d *Database) Close() {
	if d != nil && d.Pool != nil {
		d.Pool.Close()
	}
}
