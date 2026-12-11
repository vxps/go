package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"ledger/internal/cache"
	"ledger/internal/config"
	"ledger/internal/repository/pg"
	"ledger/internal/service"
)

func New(ctx context.Context, cfg config.Config) (service.Service, func() error, error) {
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("ping database: %w", err)
	}
	log.Println("connected to PostgreSQL")

	closers := []func() error{db.Close}
	var opts []service.Option

	if cfg.RedisAddr != "" {
		redisCache, err := cache.NewRedis(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
		if err != nil {
			log.Printf("redis is unavailable, cache disabled: %v", err)
		} else {
			log.Printf("connected to Redis at %s", cfg.RedisAddr)
			opts = append(opts, service.WithCache(redisCache))
			closers = append(closers, redisCache.Close)
		}
	}

	svc := service.New(
		pg.NewBudgetRepository(db),
		pg.NewExpenseRepository(db),
		opts...,
	)

	closeFn := func() error {
		var errs []error
		for i := len(closers) - 1; i >= 0; i-- {
			errs = append(errs, closers[i]())
		}
		return errors.Join(errs...)
	}

	return svc, closeFn, nil
}
