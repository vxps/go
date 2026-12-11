package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"ledger/internal/domain"
)

func TestImportTransactions(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv()

	txs := []domain.Transaction{
		{Amount: 100, Category: "food", Date: "2026-12-01"},
		{Amount: 0, Category: "food", Date: "2026-12-01"},
		{Amount: 200, Category: "", Date: "2026-12-01"},
		{Amount: 300, Category: "taxi", Date: "2026-12-02"},
		{Amount: 400, Category: "taxi", Date: "bad"},
	}

	result, err := env.svc.ImportTransactions(ctx, 1, txs, 3)
	if err != nil {
		t.Fatal(err)
	}

	if result.Accepted != 2 || result.Rejected != 3 {
		t.Fatalf("accepted=%d rejected=%d, want 2 and 3", result.Accepted, result.Rejected)
	}

	wantIndexes := []int{1, 2, 4}
	if len(result.Errors) != len(wantIndexes) {
		t.Fatalf("got %d errors, want %d", len(result.Errors), len(wantIndexes))
	}
	for i, e := range result.Errors {
		if e.Index != wantIndexes[i] {
			t.Errorf("error %d index = %d, want %d", i, e.Index, wantIndexes[i])
		}
		if e.Message == "" {
			t.Errorf("error %d has empty message", i)
		}
	}
}

func TestImportTransactionsRespectsBudget(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv()

	if _, err := env.svc.SetBudget(ctx, 1, domain.Budget{Category: "food", Limit: 1000}); err != nil {
		t.Fatal(err)
	}

	txs := make([]domain.Transaction, 50)
	for i := range txs {
		txs[i] = domain.Transaction{Amount: 100, Category: "food", Date: "2026-12-01", Description: fmt.Sprintf("item %d", i)}
	}

	result, err := env.svc.ImportTransactions(ctx, 1, txs, 8)
	if err != nil {
		t.Fatal(err)
	}

	if result.Accepted != 10 || result.Rejected != 40 {
		t.Fatalf("accepted=%d rejected=%d, want 10 and 40", result.Accepted, result.Rejected)
	}

	spent, _ := env.expenses.SumByCategory(ctx, 1, "food")
	if spent != 1000 {
		t.Fatalf("spent = %d, budget must not be exceeded", spent)
	}
}

func TestImportTransactionsCancelled(t *testing.T) {
	env := newTestEnv()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	txs := []domain.Transaction{
		{Amount: 100, Category: "food", Date: "2026-12-01"},
		{Amount: 100, Category: "food", Date: "2026-12-01"},
	}

	result, err := env.svc.ImportTransactions(ctx, 1, txs, 2)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if result.Accepted+result.Rejected > len(txs) {
		t.Fatalf("unexpected result %+v", result)
	}
}

func TestNormalizeWorkers(t *testing.T) {
	tests := []struct {
		name    string
		workers int
		jobs    int
		want    int
	}{
		{name: "default", workers: 0, jobs: 100, want: DefaultWorkers},
		{name: "custom", workers: 6, jobs: 100, want: 6},
		{name: "too many", workers: 1000, jobs: 100, want: MaxWorkers},
		{name: "more workers than jobs", workers: 8, jobs: 3, want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeWorkers(tt.workers, tt.jobs); got != tt.want {
				t.Fatalf("normalizeWorkers(%d, %d) = %d, want %d", tt.workers, tt.jobs, got, tt.want)
			}
		})
	}
}
