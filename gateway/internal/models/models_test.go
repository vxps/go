package models

import (
	"errors"
	"testing"
)

func TestTransactionRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     TransactionRequest
		wantErr error
	}{
		{name: "valid", req: TransactionRequest{Amount: 100, Category: "food", Date: "2026-12-01"}},
		{name: "zero amount", req: TransactionRequest{Amount: 0, Category: "food", Date: "2026-12-01"}, wantErr: ErrInvalidAmount},
		{name: "blank category", req: TransactionRequest{Amount: 100, Category: " ", Date: "2026-12-01"}, wantErr: ErrEmptyCategory},
		{name: "bad date", req: TransactionRequest{Amount: 100, Category: "food", Date: "2026-12-32"}, wantErr: ErrInvalidDate},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.req.Validate(); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Validate() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestBudgetRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     BudgetRequest
		wantErr error
	}{
		{name: "valid", req: BudgetRequest{Category: "food", Limit: 5000}},
		{name: "no category", req: BudgetRequest{Limit: 5000}, wantErr: ErrEmptyCategory},
		{name: "negative limit", req: BudgetRequest{Category: "food", Limit: -1}, wantErr: ErrInvalidLimit},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.req.Validate(); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Validate() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePeriod(t *testing.T) {
	tests := []struct {
		name    string
		from    string
		to      string
		wantErr error
	}{
		{name: "valid", from: "2026-12-01", to: "2026-12-31"},
		{name: "missing to", from: "2026-12-01", wantErr: ErrPeriodRequired},
		{name: "bad format", from: "01.12.2026", to: "2026-12-31", wantErr: ErrInvalidPeriod},
		{name: "reversed", from: "2026-12-31", to: "2026-12-01", wantErr: ErrReversedPeriod},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidatePeriod(tt.from, tt.to); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidatePeriod() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestCredentialsValidate(t *testing.T) {
	tests := []struct {
		name    string
		creds   Credentials
		wantErr error
	}{
		{name: "valid", creds: Credentials{Login: "alice", Password: "secret123"}},
		{name: "no login", creds: Credentials{Password: "secret123"}, wantErr: ErrEmptyLogin},
		{name: "no password", creds: Credentials{Login: "alice"}, wantErr: ErrEmptyPassword},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.creds.Validate(); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Validate() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
