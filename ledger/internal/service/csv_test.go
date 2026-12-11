package service

import (
	"context"
	"encoding/csv"
	"errors"
	"strings"
	"testing"

	"ledger/internal/domain"
)

func TestImportCSV(t *testing.T) {
	tests := []struct {
		name         string
		data         string
		wantAccepted int
		wantRejected int
		wantLines    []int
		wantErr      error
	}{
		{
			name: "comma separated",
			data: "date,category,amount,description\n" +
				"2026-12-01,food,500,lunch\n" +
				"2026-12-02,taxi,300,\n",
			wantAccepted: 2,
		},
		{
			name: "semicolon and russian date",
			data: "\xef\xbb\xbfDate;Category;Amount;Description\n" +
				"01.12.2026;food;1 500;shop\n",
			wantAccepted: 1,
		},
		{
			name: "bad rows are reported with line numbers",
			data: "date,category,amount\n" +
				"2026-12-01,food,500\n" +
				"2026-12-01,food,12.50\n" +
				"yesterday,food,100\n" +
				"2026-12-01,,100\n",
			wantAccepted: 1,
			wantRejected: 3,
			wantLines:    []int{3, 4, 5},
		},
		{
			name:    "missing columns",
			data:    "date,amount\n2026-12-01,100\n",
			wantErr: domain.ErrValidation,
		},
		{
			name:    "empty file",
			data:    "   ",
			wantErr: domain.ErrValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv()
			result, err := env.svc.ImportCSV(context.Background(), 1, []byte(tt.data), 2)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if result.Accepted != tt.wantAccepted || result.Rejected != tt.wantRejected {
				t.Fatalf("accepted=%d rejected=%d, want %d and %d (%+v)",
					result.Accepted, result.Rejected, tt.wantAccepted, tt.wantRejected, result.Errors)
			}
			for i, line := range tt.wantLines {
				if result.Errors[i].Index != line {
					t.Errorf("error %d line = %d, want %d", i, result.Errors[i].Index, line)
				}
			}
		})
	}
}

func TestExportCSV(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv()

	txs := []domain.Transaction{
		{Amount: 500, Category: "food", Description: "lunch, with friends", Date: "2026-12-01"},
		{Amount: 300, Category: "taxi", Date: "2026-12-02"},
	}
	for _, tx := range txs {
		if _, err := env.svc.AddTransaction(ctx, 1, tx); err != nil {
			t.Fatal(err)
		}
	}

	data, err := env.svc.ExportCSV(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}

	records, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
	if err != nil {
		t.Fatalf("exported csv is invalid: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("got %d records, want header and 2 rows", len(records))
	}
	if strings.Join(records[0], ",") != "id,date,category,amount,description" {
		t.Fatalf("unexpected header %v", records[0])
	}
	if records[1][4] != "lunch, with friends" {
		t.Fatalf("description was not escaped correctly: %v", records[1])
	}

	other := newTestEnv()
	result, err := other.svc.ImportCSV(ctx, 1, data, 2)
	if err != nil || result.Accepted != 2 {
		t.Fatalf("exported file must be importable: %+v, %v", result, err)
	}
}
