package domain

import (
	"errors"
	"testing"
)

func TestTransactionValidate(t *testing.T) {
	tests := []struct {
		name    string
		tx      Transaction
		wantErr error
	}{
		{
			name: "valid",
			tx:   Transaction{Amount: 100, Category: "food", Date: "2026-01-01"},
		},
		{
			name:    "zero amount",
			tx:      Transaction{Amount: 0, Category: "food", Date: "2026-01-01"},
			wantErr: ErrInvalidAmount,
		},
		{
			name:    "negative amount",
			tx:      Transaction{Amount: -100, Category: "food", Date: "2026-01-01"},
			wantErr: ErrInvalidAmount,
		},
		{
			name:    "empty category",
			tx:      Transaction{Amount: 100, Category: "  ", Date: "2026-01-01"},
			wantErr: ErrEmptyCategory,
		},
		{
			name:    "bad date format",
			tx:      Transaction{Amount: 100, Category: "food", Date: "01.01.2026"},
			wantErr: ErrInvalidDate,
		},
		{
			name:    "missing date",
			tx:      Transaction{Amount: 100, Category: "food"},
			wantErr: ErrInvalidDate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.tx.Validate()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Validate() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil && !errors.Is(err, ErrValidation) {
				t.Fatalf("error %v should wrap ErrValidation", err)
			}
		})
	}
}

func TestBudgetValidate(t *testing.T) {
	tests := []struct {
		name    string
		budget  Budget
		wantErr error
	}{
		{name: "valid", budget: Budget{Category: "food", Limit: 5000, Period: "month"}},
		{name: "zero limit", budget: Budget{Category: "food", Limit: 0}, wantErr: ErrInvalidLimit},
		{name: "negative limit", budget: Budget{Category: "food", Limit: -10}, wantErr: ErrInvalidLimit},
		{name: "empty category", budget: Budget{Limit: 100}, wantErr: ErrEmptyCategory},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.budget.Validate(); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Validate() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestParsePeriod(t *testing.T) {
	tests := []struct {
		name    string
		from    string
		to      string
		wantErr bool
	}{
		{name: "valid", from: "2026-01-01", to: "2026-01-31"},
		{name: "same day", from: "2026-01-01", to: "2026-01-01"},
		{name: "from after to", from: "2026-02-01", to: "2026-01-01", wantErr: true},
		{name: "bad from", from: "2026/01/01", to: "2026-01-31", wantErr: true},
		{name: "empty to", from: "2026-01-01", to: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := ParsePeriod(tt.from, tt.to)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParsePeriod() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, ErrValidation) {
				t.Fatalf("error %v should wrap ErrValidation", err)
			}
		})
	}
}

func TestNewCategoryReport(t *testing.T) {
	tests := []struct {
		name        string
		spent       int
		limit       int
		wantPercent float64
	}{
		{name: "half", spent: 2500, limit: 5000, wantPercent: 50},
		{name: "over limit", spent: 6000, limit: 5000, wantPercent: 120},
		{name: "rounding", spent: 1, limit: 3, wantPercent: 33.33},
		{name: "no budget", spent: 700, limit: 0, wantPercent: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewCategoryReport("food", tt.spent, tt.limit)
			if got.Percent != tt.wantPercent {
				t.Fatalf("Percent = %v, want %v", got.Percent, tt.wantPercent)
			}
		})
	}
}
