package api

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"gateway/internal/models"
)

func TestBulkImport(t *testing.T) {
	summary := models.ImportResult{
		Accepted: 1,
		Rejected: 1,
		Errors:   []models.ImportError{{Index: 1, Error: "validation error: amount must be greater than zero"}},
	}

	tests := []struct {
		name        string
		query       string
		body        string
		ledgerErr   error
		wantStatus  int
		wantWorkers int
	}{
		{
			name:        "partial success",
			query:       "?workers=3",
			body:        `[{"amount":100,"category":"food","date":"2026-12-01"},{"amount":0,"category":"food","date":"2026-12-01"}]`,
			wantStatus:  http.StatusOK,
			wantWorkers: 3,
		},
		{name: "default workers", body: `[{"amount":100,"category":"food","date":"2026-12-01"}]`, wantStatus: http.StatusOK},
		{name: "empty array", body: `[]`, wantStatus: http.StatusBadRequest},
		{name: "object instead of array", body: `{"amount":1}`, wantStatus: http.StatusBadRequest},
		{name: "bad workers", query: "?workers=zero", body: `[{"amount":1}]`, wantStatus: http.StatusBadRequest},
		{
			name:       "interrupted by timeout",
			body:       `[{"amount":100,"category":"food","date":"2026-12-01"}]`,
			ledgerErr:  status.Error(codes.DeadlineExceeded, "import interrupted: accepted 0, rejected 0"),
			wantStatus: http.StatusGatewayTimeout,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ledger := &fakeLedger{result: summary, err: tt.ledgerErr}
			rec := doRequest(newTestRouter(ledger, fakeAuth{}, 0), http.MethodPost, "/api/transactions/bulk"+tt.query, tt.body, nil)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if rec.Code != http.StatusOK {
				return
			}
			if ledger.gotWorkers != tt.wantWorkers {
				t.Fatalf("workers = %d, want %d", ledger.gotWorkers, tt.wantWorkers)
			}

			var got models.ImportResult
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.Accepted != 1 || got.Rejected != 1 || got.Errors[0].Index != 1 {
				t.Fatalf("unexpected summary %+v", got)
			}
		})
	}
}

func TestImportCSV(t *testing.T) {
	csvData := "date,category,amount\n2026-12-01,food,500\n"

	t.Run("raw body", func(t *testing.T) {
		ledger := &fakeLedger{result: models.ImportResult{Accepted: 1, Errors: []models.ImportError{}}}
		rec := doRequest(newTestRouter(ledger, fakeAuth{}, 0), http.MethodPost, "/api/transactions/import?workers=2", csvData,
			map[string]string{"Content-Type": "text/csv"})

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
		}
		if string(ledger.gotCSV) != csvData || ledger.gotWorkers != 2 {
			t.Fatalf("ledger got %q with %d workers", ledger.gotCSV, ledger.gotWorkers)
		}
	})

	t.Run("multipart file", func(t *testing.T) {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		part, err := form.CreateFormFile("file", "bank.csv")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write([]byte(csvData))
		_ = form.Close()

		ledger := &fakeLedger{result: models.ImportResult{Accepted: 1}}
		req := httptest.NewRequest(http.MethodPost, "/api/transactions/import", &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+validToken)
		rec := httptest.NewRecorder()
		newTestRouter(ledger, fakeAuth{}, 0).ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
		}
		if string(ledger.gotCSV) != csvData {
			t.Fatalf("ledger got %q", ledger.gotCSV)
		}
	})

	t.Run("empty body", func(t *testing.T) {
		rec := doRequest(newTestRouter(&fakeLedger{}, fakeAuth{}, 0), http.MethodPost, "/api/transactions/import", "", nil)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("bad header from ledger", func(t *testing.T) {
		ledger := &fakeLedger{err: status.Error(codes.InvalidArgument, "validation error: csv header must contain date, category and amount")}
		rec := doRequest(newTestRouter(ledger, fakeAuth{}, 0), http.MethodPost, "/api/transactions/import", "a,b\n1,2\n", nil)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})
}

func TestExportCSV(t *testing.T) {
	ledger := &fakeLedger{csv: []byte("id,date,category,amount,description\n1,2026-12-01,food,500,lunch\n")}
	rec := doRequest(newTestRouter(ledger, fakeAuth{}, 0), http.MethodGet, "/api/transactions/export.csv", "", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/csv; charset=utf-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); cd == "" {
		t.Fatal("Content-Disposition is missing")
	}
	if rec.Body.String() != string(ledger.csv) {
		t.Fatalf("body = %q", rec.Body.String())
	}
}
