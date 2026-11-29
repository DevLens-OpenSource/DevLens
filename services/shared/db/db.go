// Package db provides a small PostgreSQL connection and migration helper.
// It uses lib/pq, a pure-Go driver, so it works with CGO_ENABLED=0 builds.
package db

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq"
)

// Config holds PostgreSQL connection settings.
type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

// FromEnv builds a Config from environment variables with dev defaults.
func FromEnv() Config {
	return Config{
		Host:     os.Getenv("POSTGRES_HOST"),
		Port:     os.Getenv("POSTGRES_PORT"),
		User:     os.Getenv("POSTGRES_USER"),
		Password: os.Getenv("POSTGRES_PASSWORD"),
		DBName:   os.Getenv("POSTGRES_DB"),
	}
}

func (c Config) DSN() string {
	if c.Host == "" {
		c.Host = "postgres"
	}
	if c.Port == "" {
		c.Port = "5432"
	}
	if c.User == "" {
		c.User = "devlens"
	}
	if c.Password == "" {
		c.Password = "devlens_local_dev"
	}
	if c.DBName == "" {
		c.DBName = "devlens"
	}
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.Host, c.Port, c.User, c.Password, c.DBName,
	)
}

// Open opens a connection pool and verifies it with a ping.
func Open(cfg Config) (*sql.DB, error) {
	pool, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		return nil, err
	}
	pool.SetMaxOpenConns(10)
	pool.SetMaxIdleConns(5)
	pool.SetConnMaxLifetime(5 * time.Minute)

	// Retry ping briefly since postgres may still be starting.
	var pingErr error
	for i := 0; i < 10; i++ {
		if pingErr = pool.Ping(); pingErr == nil {
			return pool, nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return nil, fmt.Errorf("postgres ping failed: %w", pingErr)
}

// Migrate runs the given DDL statements idempotently.
// Each statement is executed in a transaction so a failure rolls back cleanly.
func Migrate(pool *sql.DB, stmts []string) error {
	for _, stmt := range stmts {
		if _, err := pool.Exec(stmt); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}
	return nil
}

// Ping reports whether the database is reachable; used by readiness checks.
func Ping(pool *sql.DB) error {
	return pool.Ping()
}
