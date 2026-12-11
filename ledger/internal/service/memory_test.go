package service

import (
	"context"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"ledger/internal/domain"
)

type memoryBudgets struct {
	mu    sync.Mutex
	items map[int64]map[string]domain.Budget
	lists atomic.Int64
}

func newMemoryBudgets() *memoryBudgets {
	return &memoryBudgets{items: make(map[int64]map[string]domain.Budget)}
}

func (r *memoryBudgets) Upsert(_ context.Context, b domain.Budget) (domain.Budget, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.items[b.UserID] == nil {
		r.items[b.UserID] = make(map[string]domain.Budget)
	}
	r.items[b.UserID][b.Category] = b
	return b, nil
}

func (r *memoryBudgets) GetByCategory(_ context.Context, userID int64, category string) (domain.Budget, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.items[userID][category]
	if !ok {
		return domain.Budget{}, domain.ErrNotFound
	}
	return b, nil
}

func (r *memoryBudgets) List(_ context.Context, userID int64) ([]domain.Budget, error) {
	r.lists.Add(1)
	r.mu.Lock()
	defer r.mu.Unlock()
	budgets := make([]domain.Budget, 0, len(r.items[userID]))
	for _, b := range r.items[userID] {
		budgets = append(budgets, b)
	}
	sort.Slice(budgets, func(i, j int) bool { return budgets[i].Category < budgets[j].Category })
	return budgets, nil
}

type memoryExpenses struct {
	mu     sync.Mutex
	items  []domain.Transaction
	nextID int64
	delay  time.Duration
	sums   atomic.Int64
}

func (r *memoryExpenses) Add(_ context.Context, tx domain.Transaction) (domain.Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	tx.ID = r.nextID
	r.items = append(r.items, tx)
	return tx, nil
}

func (r *memoryExpenses) List(_ context.Context, userID int64) ([]domain.Transaction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	txs := make([]domain.Transaction, 0)
	for _, tx := range r.items {
		if tx.UserID == userID {
			txs = append(txs, tx)
		}
	}
	return txs, nil
}

func (r *memoryExpenses) SumByCategory(_ context.Context, userID int64, category string) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	total := 0
	for _, tx := range r.items {
		if tx.UserID == userID && tx.Category == category {
			total += tx.Amount
		}
	}
	return total, nil
}

func (r *memoryExpenses) SumByCategoryPeriod(ctx context.Context, userID int64, category string, from, to time.Time) (int, error) {
	r.sums.Add(1)
	if r.delay > 0 {
		select {
		case <-time.After(r.delay):
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}

	start, end := from.Format(domain.DateLayout), to.Format(domain.DateLayout)
	r.mu.Lock()
	defer r.mu.Unlock()
	total := 0
	for _, tx := range r.items {
		if tx.UserID == userID && tx.Category == category && tx.Date >= start && tx.Date <= end {
			total += tx.Amount
		}
	}
	return total, nil
}

func (r *memoryExpenses) Categories(_ context.Context, userID int64, from, to time.Time) ([]string, error) {
	start, end := from.Format(domain.DateLayout), to.Format(domain.DateLayout)
	r.mu.Lock()
	defer r.mu.Unlock()
	seen := make(map[string]struct{})
	categories := make([]string, 0)
	for _, tx := range r.items {
		if tx.UserID != userID || tx.Date < start || tx.Date > end {
			continue
		}
		if _, ok := seen[tx.Category]; !ok {
			seen[tx.Category] = struct{}{}
			categories = append(categories, tx.Category)
		}
	}
	sort.Strings(categories)
	return categories, nil
}

type memoryCache struct {
	mu    sync.Mutex
	items map[string][]byte
}

func newMemoryCache() *memoryCache {
	return &memoryCache{items: make(map[string][]byte)}
}

func (c *memoryCache) Get(_ context.Context, key string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	value, ok := c.items[key]
	if !ok {
		return nil, domain.ErrCacheMiss
	}
	return value, nil
}

func (c *memoryCache) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = value
	return nil
}

func (c *memoryCache) Delete(_ context.Context, keys ...string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, key := range keys {
		delete(c.items, key)
	}
	return nil
}

type testEnv struct {
	svc      *LedgerService
	budgets  *memoryBudgets
	expenses *memoryExpenses
	cache    *memoryCache
}

func newTestEnv(opts ...Option) testEnv {
	env := testEnv{
		budgets:  newMemoryBudgets(),
		expenses: &memoryExpenses{},
		cache:    newMemoryCache(),
	}
	opts = append([]Option{WithCache(env.cache), WithHeartbeatPeriod(10 * time.Millisecond)}, opts...)
	env.svc = New(env.budgets, env.expenses, opts...)
	return env
}
