package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"gateway/internal/models"
)

func decodeError(t *testing.T, body string) string {
	t.Helper()
	var resp models.ErrorResponse
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Fatalf("response is not a json error: %q", body)
	}
	return resp.Error
}

func TestBudgetHandlers(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		ledgerErr  error
		wantStatus int
	}{
		{name: "create", method: http.MethodPost, body: `{"category":"food","limit":5000,"period":"month"}`, wantStatus: http.StatusCreated},
		{name: "broken json", method: http.MethodPost, body: `{"category":"food","limit":`, wantStatus: http.StatusBadRequest},
		{name: "zero limit", method: http.MethodPost, body: `{"category":"food","limit":0}`, wantStatus: http.StatusBadRequest},
		{name: "ledger failure", method: http.MethodPost, body: `{"category":"food","limit":10}`, ledgerErr: status.Error(codes.Internal, "db down"), wantStatus: http.StatusInternalServerError},
		{name: "list", method: http.MethodGet, wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ledger := &fakeLedger{err: tt.ledgerErr, budgets: []models.Budget{{Category: "food", Limit: 5000}}}
			rec := doRequest(newTestRouter(ledger, fakeAuth{}, 0), tt.method, "/api/budgets", tt.body, nil)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
				t.Fatalf("unexpected Content-Type %q", ct)
			}
			if rec.Code >= 400 {
				if msg := decodeError(t, rec.Body.String()); msg == "" {
					t.Fatal("error message is empty")
				}
				return
			}
			if ledger.gotUserID != 7 {
				t.Fatalf("user id from token was not passed to ledger, got %d", ledger.gotUserID)
			}
		})
	}
}

func TestTransactionHandlers(t *testing.T) {
	valid := `{"amount":3000,"category":"food","description":"lunch","date":"2026-12-11"}`

	tests := []struct {
		name       string
		body       string
		ledgerErr  error
		wantStatus int
		wantError  string
	}{
		{name: "created", body: valid, wantStatus: http.StatusCreated},
		{name: "budget exceeded", body: valid, ledgerErr: status.Error(codes.FailedPrecondition, "budget exceeded"), wantStatus: http.StatusConflict, wantError: "budget exceeded"},
		{name: "ledger validation", body: valid, ledgerErr: status.Error(codes.InvalidArgument, "validation error: bad"), wantStatus: http.StatusBadRequest},
		{name: "negative amount", body: `{"amount":-1,"category":"food","date":"2026-12-11"}`, wantStatus: http.StatusBadRequest, wantError: models.ErrInvalidAmount.Error()},
		{name: "bad date", body: `{"amount":1,"category":"food","date":"11.12.2026"}`, wantStatus: http.StatusBadRequest, wantError: models.ErrInvalidDate.Error()},
		{name: "not json", body: `amount=1`, wantStatus: http.StatusBadRequest, wantError: "invalid request body"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ledger := &fakeLedger{err: tt.ledgerErr}
			rec := doRequest(newTestRouter(ledger, fakeAuth{}, 0), http.MethodPost, "/api/transactions", tt.body, nil)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantError != "" {
				if got := decodeError(t, rec.Body.String()); got != tt.wantError {
					t.Fatalf("error = %q, want %q", got, tt.wantError)
				}
			}
		})
	}
}

func TestListTransactions(t *testing.T) {
	ledger := &fakeLedger{txs: []models.Transaction{{ID: 1, Amount: 100, Category: "food", Date: "2026-12-01"}}}
	rec := doRequest(newTestRouter(ledger, fakeAuth{}, 0), http.MethodGet, "/api/transactions", "", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var txs []models.Transaction
	if err := json.Unmarshal(rec.Body.Bytes(), &txs); err != nil || len(txs) != 1 || txs[0].Amount != 100 {
		t.Fatalf("unexpected body %s", rec.Body.String())
	}
}

func TestReportSummary(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantStatus int
	}{
		{name: "ok", query: "?from=2026-12-01&to=2026-12-31", wantStatus: http.StatusOK},
		{name: "missing params", query: "?from=2026-12-01", wantStatus: http.StatusBadRequest},
		{name: "bad date", query: "?from=2026-12-01&to=31.12.2026", wantStatus: http.StatusBadRequest},
		{name: "reversed", query: "?from=2026-12-31&to=2026-12-01", wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ledger := &fakeLedger{report: models.Report{
				Total:      3000,
				Totals:     map[string]float64{"food": 3000},
				Categories: []models.CategorySummary{{Category: "food", Spent: 3000, Limit: 5000, Percent: 60}},
			}}
			rec := doRequest(newTestRouter(ledger, fakeAuth{}, 0), http.MethodGet, "/api/reports/summary"+tt.query, "", nil)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if rec.Code != http.StatusOK {
				return
			}

			var report models.Report
			if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
				t.Fatal(err)
			}
			if report.Totals["food"] != 3000 || report.Categories[0].Percent != 60 || report.From != "2026-12-01" {
				t.Fatalf("unexpected report %+v", report)
			}
		})
	}
}

func TestHTTPError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "invalid argument", err: status.Error(codes.InvalidArgument, "bad"), want: http.StatusBadRequest},
		{name: "failed precondition", err: status.Error(codes.FailedPrecondition, "budget exceeded"), want: http.StatusConflict},
		{name: "aborted", err: status.Error(codes.Aborted, "budget exceeded"), want: http.StatusConflict},
		{name: "already exists", err: status.Error(codes.AlreadyExists, "user exists"), want: http.StatusConflict},
		{name: "unauthenticated", err: status.Error(codes.Unauthenticated, "wrong password"), want: http.StatusUnauthorized},
		{name: "deadline", err: status.Error(codes.DeadlineExceeded, "context deadline exceeded"), want: http.StatusGatewayTimeout},
		{name: "unavailable", err: status.Error(codes.Unavailable, "connection refused"), want: http.StatusInternalServerError},
		{name: "internal", err: status.Error(codes.Internal, "boom"), want: http.StatusInternalServerError},
		{name: "plain error", err: http.ErrHandlerTimeout, want: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _ := httpError(tt.err); got != tt.want {
				t.Fatalf("httpError() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestAuthHandlers(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		authErr    error
		wantStatus int
	}{
		{name: "register", path: "/api/auth/register", body: `{"login":"alice","password":"secret123"}`, wantStatus: http.StatusCreated},
		{name: "register duplicate", path: "/api/auth/register", body: `{"login":"alice","password":"secret123"}`, authErr: status.Error(codes.AlreadyExists, "user already exists"), wantStatus: http.StatusConflict},
		{name: "register empty password", path: "/api/auth/register", body: `{"login":"alice"}`, wantStatus: http.StatusBadRequest},
		{name: "login", path: "/api/auth/login", body: `{"login":"alice","password":"secret123"}`, wantStatus: http.StatusOK},
		{name: "login wrong password", path: "/api/auth/login", body: `{"login":"alice","password":"nope123"}`, authErr: status.Error(codes.Unauthenticated, "invalid login or password"), wantStatus: http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newTestRouter(&fakeLedger{}, fakeAuth{err: tt.authErr}, 0)
			rec := doRequest(router, http.MethodPost, tt.path, tt.body, map[string]string{"Authorization": ""})

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.name == "login" && !strings.Contains(rec.Body.String(), `"access_token"`) {
				t.Fatalf("token missing in %s", rec.Body.String())
			}
		})
	}
}

func TestPublicEndpoints(t *testing.T) {
	router := newTestRouter(&fakeLedger{}, fakeAuth{}, 0)

	tests := []struct {
		path       string
		wantStatus int
		wantBody   string
	}{
		{path: "/ping", wantStatus: http.StatusOK, wantBody: "pong"},
		{path: "/ready", wantStatus: http.StatusOK, wantBody: "ready"},
		{path: "/docs", wantStatus: http.StatusOK, wantBody: "swagger-ui"},
		{path: "/openapi.yaml", wantStatus: http.StatusOK, wantBody: "openapi: 3.0.3"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := doRequest(router, http.MethodGet, tt.path, "", map[string]string{"Authorization": ""})
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Fatalf("body %q does not contain %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}
