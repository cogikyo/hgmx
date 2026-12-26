// Package pg supplies Postgres connections, column types and query scopes.
package pg

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/cogikyo/hgmx/pg/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	// ErrNotFound is the no-record outcome, tested with errors.Is.
	ErrNotFound = gorm.ErrRecordNotFound
	// ErrDuplicate is a unique-constraint violation, tested with errors.Is.
	ErrDuplicate = gorm.ErrDuplicatedKey
	// ErrForeignKey is a foreign-key violation, tested with errors.Is.
	ErrForeignKey = gorm.ErrForeignKeyViolated
)

// Open reads libpq-compatible PG* settings and opens a pool without pinging.
// The pool opens at most 5 connections. Callers wait when all 5 are in use.
// To raise the limit, call SetMaxOpenConns on the pool returned by db.DB().
// The caller must [Close] the pool; SQL logs use placeholders, not bound values.
func Open(log *slog.Logger) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.New(postgres.Config{}), config.Gorm(log))
	if err != nil {
		return nil, err
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	pool.SetMaxOpenConns(5)
	return db, nil
}

// Ping checks connectivity within 5 seconds without closing db on failure.
func Ping(ctx context.Context, db *gorm.DB) error {
	pool, err := db.DB()
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.PingContext(ctx); err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	return nil
}

// Close closes db's pool and returns ctx.Err() if ctx ends first.
// Pool closure continues after cancellation; drain requests before calling.
func Close(ctx context.Context, db *gorm.DB) error {
	pool, err := db.DB()
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- pool.Close() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
