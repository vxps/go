package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"ledger/internal/domain"
)

const (
	budgetsCacheTTL = 30 * time.Second
	reportCacheTTL  = 30 * time.Second
	heartbeatPeriod = 400 * time.Millisecond
)

type Service interface {
	SetBudget(ctx context.Context, userID int64, budget domain.Budget) (domain.Budget, error)
	ListBudgets(ctx context.Context, userID int64) ([]domain.Budget, error)
	AddTransaction(ctx context.Context, userID int64, tx domain.Transaction) (domain.Transaction, error)
	ListTransactions(ctx context.Context, userID int64) ([]domain.Transaction, error)
	GetReportSummary(ctx context.Context, userID int64, from, to string) (domain.ReportSummary, error)
	ImportTransactions(ctx context.Context, userID int64, txs []domain.Transaction, workers int) (domain.ImportResult, error)
	ImportCSV(ctx context.Context, userID int64, data []byte, workers int) (domain.ImportResult, error)
	ExportCSV(ctx context.Context, userID int64) ([]byte, error)
}

type Option func(*LedgerService)

func WithCache(cache domain.Cache) Option {
	return func(s *LedgerService) {
		if cache != nil {
			s.cache = cache
		}
	}
}

func WithHeartbeatPeriod(period time.Duration) Option {
	return func(s *LedgerService) {
		if period > 0 {
			s.heartbeatPeriod = period
		}
	}
}

type LedgerService struct {
	budgets         domain.BudgetRepository
	expenses        domain.ExpenseRepository
	cache           domain.Cache
	locks           *keyedMutex
	heartbeatPeriod time.Duration
}

func New(budgets domain.BudgetRepository, expenses domain.ExpenseRepository, opts ...Option) *LedgerService {
	s := &LedgerService{
		budgets:         budgets,
		expenses:        expenses,
		cache:           noopCache{},
		locks:           newKeyedMutex(),
		heartbeatPeriod: heartbeatPeriod,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *LedgerService) SetBudget(ctx context.Context, userID int64, budget domain.Budget) (domain.Budget, error) {
	budget.UserID = userID
	budget.Category = strings.TrimSpace(budget.Category)
	if err := budget.Validate(); err != nil {
		return domain.Budget{}, err
	}

	saved, err := s.budgets.Upsert(ctx, budget)
	if err != nil {
		return domain.Budget{}, fmt.Errorf("save budget: %w", err)
	}

	if err := s.cache.Delete(ctx, budgetsCacheKey(userID)); err != nil {
		log.Printf("cache: delete budgets for user %d: %v", userID, err)
	}
	return saved, nil
}

func (s *LedgerService) ListBudgets(ctx context.Context, userID int64) ([]domain.Budget, error) {
	key := budgetsCacheKey(userID)

	if cached, err := s.cache.Get(ctx, key); err == nil {
		var budgets []domain.Budget
		if err := json.Unmarshal(cached, &budgets); err == nil {
			return budgets, nil
		}
	} else if !errors.Is(err, domain.ErrCacheMiss) {
		log.Printf("cache: read %s: %v", key, err)
	}

	budgets, err := s.budgets.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list budgets: %w", err)
	}

	if data, err := json.Marshal(budgets); err == nil {
		if err := s.cache.Set(ctx, key, data, budgetsCacheTTL); err != nil {
			log.Printf("cache: write %s: %v", key, err)
		}
	}
	return budgets, nil
}

func (s *LedgerService) AddTransaction(ctx context.Context, userID int64, tx domain.Transaction) (domain.Transaction, error) {
	tx.UserID = userID
	tx.Category = strings.TrimSpace(tx.Category)
	if err := tx.Validate(); err != nil {
		return domain.Transaction{}, err
	}

	unlock := s.locks.Lock(fmt.Sprintf("%d:%s", userID, tx.Category))
	defer unlock()

	if err := s.checkBudget(ctx, tx); err != nil {
		return domain.Transaction{}, err
	}

	created, err := s.expenses.Add(ctx, tx)
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("save transaction: %w", err)
	}
	return created, nil
}

func (s *LedgerService) ListTransactions(ctx context.Context, userID int64) ([]domain.Transaction, error) {
	txs, err := s.expenses.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}
	return txs, nil
}

func (s *LedgerService) checkBudget(ctx context.Context, tx domain.Transaction) error {
	budget, err := s.budgets.GetByCategory(ctx, tx.UserID, tx.Category)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get budget: %w", err)
	}

	spent, err := s.expenses.SumByCategory(ctx, tx.UserID, tx.Category)
	if err != nil {
		return fmt.Errorf("sum expenses: %w", err)
	}

	if spent+tx.Amount > budget.Limit {
		return domain.ErrBudgetExceeded
	}
	return nil
}

func budgetsCacheKey(userID int64) string {
	return fmt.Sprintf("budgets:%d", userID)
}

type keyedMutex struct {
	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

func newKeyedMutex() *keyedMutex {
	return &keyedMutex{locks: make(map[string]*sync.Mutex)}
}

func (k *keyedMutex) Lock(key string) func() {
	k.mu.Lock()
	lock, ok := k.locks[key]
	if !ok {
		lock = &sync.Mutex{}
		k.locks[key] = lock
	}
	k.mu.Unlock()

	lock.Lock()
	return lock.Unlock
}

type noopCache struct{}

func (noopCache) Get(context.Context, string) ([]byte, error) {
	return nil, domain.ErrCacheMiss
}

func (noopCache) Set(context.Context, string, []byte, time.Duration) error {
	return nil
}

func (noopCache) Delete(context.Context, ...string) error {
	return nil
}
