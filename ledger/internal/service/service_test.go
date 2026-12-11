package service

import (
	"context"
	"errors"
	"testing"

	"ledger/internal/domain"
)

func TestAddTransaction(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		budget  *domain.Budget
		spent   int
		tx      domain.Transaction
		wantErr error
	}{
		{
			name:   "within budget",
			budget: &domain.Budget{Category: "food", Limit: 5000},
			spent:  3000,
			tx:     domain.Transaction{Amount: 2000, Category: "food", Date: "2026-12-01"},
		},
		{
			name:    "exceeds budget",
			budget:  &domain.Budget{Category: "food", Limit: 5000},
			spent:   3000,
			tx:      domain.Transaction{Amount: 2001, Category: "food", Date: "2026-12-01"},
			wantErr: domain.ErrBudgetExceeded,
		},
		{
			name: "no budget for category",
			tx:   domain.Transaction{Amount: 100000, Category: "travel", Date: "2026-12-01"},
		},
		{
			name:    "invalid amount",
			tx:      domain.Transaction{Amount: 0, Category: "food", Date: "2026-12-01"},
			wantErr: domain.ErrInvalidAmount,
		},
		{
			name:    "invalid date",
			tx:      domain.Transaction{Amount: 10, Category: "food", Date: "2026-13-01"},
			wantErr: domain.ErrInvalidDate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv()
			if tt.budget != nil {
				if _, err := env.svc.SetBudget(ctx, 1, *tt.budget); err != nil {
					t.Fatalf("SetBudget() error = %v", err)
				}
			}
			if tt.spent > 0 {
				seed := domain.Transaction{Amount: tt.spent, Category: tt.tx.Category, Date: "2026-11-01"}
				if _, err := env.svc.AddTransaction(ctx, 1, seed); err != nil {
					t.Fatalf("seed AddTransaction() error = %v", err)
				}
			}

			before, _ := env.expenses.List(ctx, 1)
			created, err := env.svc.AddTransaction(ctx, 1, tt.tx)
			after, _ := env.expenses.List(ctx, 1)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("AddTransaction() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if len(after) != len(before) {
					t.Fatalf("transaction must not be saved on error")
				}
				return
			}
			if created.ID == 0 || created.UserID != 1 {
				t.Fatalf("unexpected created transaction: %+v", created)
			}
		})
	}
}

func TestBudgetsAreSeparatedByUser(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv()

	if _, err := env.svc.SetBudget(ctx, 1, domain.Budget{Category: "food", Limit: 100}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.AddTransaction(ctx, 2, domain.Transaction{Amount: 500, Category: "food", Date: "2026-12-01"}); err != nil {
		t.Fatalf("user 2 has no budget, got error %v", err)
	}
	if _, err := env.svc.AddTransaction(ctx, 1, domain.Transaction{Amount: 500, Category: "food", Date: "2026-12-01"}); !errors.Is(err, domain.ErrBudgetExceeded) {
		t.Fatalf("user 1 should hit budget, got %v", err)
	}

	txs, err := env.svc.ListTransactions(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(txs) != 0 {
		t.Fatalf("user 1 must not see transactions of user 2, got %d", len(txs))
	}
}

func TestSetBudgetUpdatesExisting(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv()

	for _, limit := range []int{1000, 3000} {
		if _, err := env.svc.SetBudget(ctx, 1, domain.Budget{Category: "food", Limit: limit, Period: "month"}); err != nil {
			t.Fatal(err)
		}
	}

	budgets, err := env.svc.ListBudgets(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(budgets) != 1 || budgets[0].Limit != 3000 {
		t.Fatalf("expected one budget with limit 3000, got %+v", budgets)
	}
}

func TestListBudgetsCache(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv()

	if _, err := env.svc.SetBudget(ctx, 1, domain.Budget{Category: "food", Limit: 1000}); err != nil {
		t.Fatal(err)
	}

	for range 3 {
		if _, err := env.svc.ListBudgets(ctx, 1); err != nil {
			t.Fatal(err)
		}
	}
	if got := env.budgets.lists.Load(); got != 1 {
		t.Fatalf("repository List called %d times, want 1", got)
	}

	if _, err := env.svc.SetBudget(ctx, 1, domain.Budget{Category: "taxi", Limit: 500}); err != nil {
		t.Fatal(err)
	}
	budgets, err := env.svc.ListBudgets(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(budgets) != 2 {
		t.Fatalf("cache must be invalidated after SetBudget, got %d budgets", len(budgets))
	}
}
