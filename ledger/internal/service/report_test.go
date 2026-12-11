package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"ledger/internal/domain"
)

func seedReport(t *testing.T, env testEnv) {
	t.Helper()
	ctx := context.Background()

	budgets := []domain.Budget{
		{Category: "food", Limit: 10000},
		{Category: "gym", Limit: 3000},
	}
	for _, b := range budgets {
		if _, err := env.svc.SetBudget(ctx, 1, b); err != nil {
			t.Fatal(err)
		}
	}

	txs := []domain.Transaction{
		{Amount: 2500, Category: "food", Date: "2026-12-01"},
		{Amount: 2500, Category: "food", Date: "2026-12-10"},
		{Amount: 700, Category: "taxi", Date: "2026-12-05"},
		{Amount: 900, Category: "taxi", Date: "2026-11-30"},
	}
	for _, tx := range txs {
		if _, err := env.svc.AddTransaction(ctx, 1, tx); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGetReportSummary(t *testing.T) {
	env := newTestEnv()
	seedReport(t, env)

	report, err := env.svc.GetReportSummary(context.Background(), 1, "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]domain.CategoryReport{
		"food": {Category: "food", Spent: 5000, Limit: 10000, Percent: 50},
		"gym":  {Category: "gym", Spent: 0, Limit: 3000, Percent: 0},
		"taxi": {Category: "taxi", Spent: 700, Limit: 0, Percent: 0},
	}

	if len(report.Categories) != len(want) {
		t.Fatalf("got %d categories, want %d: %+v", len(report.Categories), len(want), report.Categories)
	}
	for _, got := range report.Categories {
		if got != want[got.Category] {
			t.Errorf("category %s = %+v, want %+v", got.Category, got, want[got.Category])
		}
	}
	if report.Total != 5700 {
		t.Errorf("Total = %d, want 5700", report.Total)
	}
	if report.From != "2026-12-01" || report.To != "2026-12-31" {
		t.Errorf("unexpected period %s - %s", report.From, report.To)
	}
}

func TestGetReportSummaryUsesCache(t *testing.T) {
	env := newTestEnv()
	seedReport(t, env)
	ctx := context.Background()

	first, err := env.svc.GetReportSummary(ctx, 1, "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	callsAfterFirst := env.expenses.sums.Load()

	second, err := env.svc.GetReportSummary(ctx, 1, "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}

	if env.expenses.sums.Load() != callsAfterFirst {
		t.Fatalf("second call must be served from cache")
	}
	if first.Total != second.Total {
		t.Fatalf("cached report differs: %d != %d", first.Total, second.Total)
	}
}

func TestGetReportSummaryValidation(t *testing.T) {
	env := newTestEnv()

	tests := []struct {
		name string
		from string
		to   string
	}{
		{name: "bad from", from: "12-01-2026", to: "2026-12-31"},
		{name: "reversed period", from: "2026-12-31", to: "2026-12-01"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := env.svc.GetReportSummary(context.Background(), 1, tt.from, tt.to)
			if !errors.Is(err, domain.ErrValidation) {
				t.Fatalf("error = %v, want validation error", err)
			}
		})
	}
}

func TestGetReportSummaryTimeout(t *testing.T) {
	env := newTestEnv()
	seedReport(t, env)
	env.expenses.delay = 200 * time.Millisecond

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err := env.svc.GetReportSummary(ctx, 1, "2026-12-01", "2026-12-31")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context.DeadlineExceeded", err)
	}
}
