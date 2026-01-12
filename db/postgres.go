package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

type PgConfig struct {
	Host               string
	Port               string
	Dbname             string
	User               string
	Pass               string
	Timeout            int
	SslMode            string
	MaxConnections     int
	MaxIdleConnections int
}

var PgConnection *sql.DB

func Connect(pg PgConfig) error {
	return setPostgresConnection(pg)
}

func setPostgresConnection(cfg PgConfig) error {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s connect_timeout=%d",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Pass,
		cfg.Dbname,
		cfg.SslMode,
		cfg.Timeout,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("failed to open postgres connection: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxConnections)
	db.SetMaxIdleConns(cfg.MaxIdleConnections)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Test connection with timeout context
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return fmt.Errorf("failed to ping postgres: %w", err)
	}

	PgConnection = db
	return nil
}

func CheckPostgresConnection(db *sql.DB) error {
	return db.Ping()
}
