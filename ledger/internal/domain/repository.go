package domain

import (
	"context"
	"time"
)

type BudgetRepository interface {
	Upsert(ctx context.Context, budget Budget) (Budget, error)
	GetByCategory(ctx context.Context, userID int64, category string) (Budget, error)
	List(ctx context.Context, userID int64) ([]Budget, error)
}

type ExpenseRepository interface {
	Add(ctx context.Context, tx Transaction) (Transaction, error)
	List(ctx context.Context, userID int64) ([]Transaction, error)
	SumByCategory(ctx context.Context, userID int64, category string) (int, error)
	SumByCategoryPeriod(ctx context.Context, userID int64, category string, from, to time.Time) (int, error)
	Categories(ctx context.Context, userID int64, from, to time.Time) ([]string, error)
}

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, keys ...string) error
}
