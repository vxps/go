package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"gateway/internal/models"
	"gateway/internal/userctx"
)

const validToken = "valid-token"

type fakeVerifier struct{}

func (fakeVerifier) Verify(token string) (int64, error) {
	if token != validToken {
		return 0, errors.New("invalid token")
	}
	return 7, nil
}

type fakeReadiness struct {
	err error
}

func (f fakeReadiness) Ready(context.Context) error {
	return f.err
}

type fakeLedger struct {
	err        error
	block      bool
	budgets    []models.Budget
	txs        []models.Transaction
	report     models.Report
	result     models.ImportResult
	csv        []byte
	gotUserID  int64
	gotWorkers int
	gotCSV     []byte
	gotBulk    []models.TransactionRequest
}

func (f *fakeLedger) call(ctx context.Context) error {
	f.gotUserID, _ = userctx.UserID(ctx)
	if f.block {
		<-ctx.Done()
		return ctx.Err()
	}
	return f.err
}

func (f *fakeLedger) SetBudget(ctx context.Context, req models.BudgetRequest) (models.Budget, error) {
	if err := f.call(ctx); err != nil {
		return models.Budget{}, err
	}
	return models.Budget{Category: req.Category, Limit: req.Limit, Period: req.Period}, nil
}

func (f *fakeLedger) ListBudgets(ctx context.Context) ([]models.Budget, error) {
	if err := f.call(ctx); err != nil {
		return nil, err
	}
	return f.budgets, nil
}

func (f *fakeLedger) AddTransaction(ctx context.Context, req models.TransactionRequest) (models.Transaction, error) {
	if err := f.call(ctx); err != nil {
		return models.Transaction{}, err
	}
	return models.Transaction{ID: 1, Amount: req.Amount, Category: req.Category, Description: req.Description, Date: req.Date}, nil
}

func (f *fakeLedger) ListTransactions(ctx context.Context) ([]models.Transaction, error) {
	if err := f.call(ctx); err != nil {
		return nil, err
	}
	return f.txs, nil
}

func (f *fakeLedger) ReportSummary(ctx context.Context, from, to string) (models.Report, error) {
	if err := f.call(ctx); err != nil {
		return models.Report{}, err
	}
	report := f.report
	report.From, report.To = from, to
	return report, nil
}

func (f *fakeLedger) ImportTransactions(ctx context.Context, txs []models.TransactionRequest, workers int) (models.ImportResult, error) {
	f.gotBulk, f.gotWorkers = txs, workers
	if err := f.call(ctx); err != nil {
		return models.ImportResult{}, err
	}
	return f.result, nil
}

func (f *fakeLedger) ImportCSV(ctx context.Context, data []byte, workers int) (models.ImportResult, error) {
	f.gotCSV, f.gotWorkers = data, workers
	if err := f.call(ctx); err != nil {
		return models.ImportResult{}, err
	}
	return f.result, nil
}

func (f *fakeLedger) ExportCSV(ctx context.Context) ([]byte, error) {
	if err := f.call(ctx); err != nil {
		return nil, err
	}
	return f.csv, nil
}

type fakeAuth struct {
	err error
}

func (f fakeAuth) Register(_ context.Context, creds models.Credentials) (models.User, error) {
	if f.err != nil {
		return models.User{}, f.err
	}
	return models.User{ID: 1, Login: creds.Login}, nil
}

func (f fakeAuth) Login(context.Context, models.Credentials) (models.Token, error) {
	if f.err != nil {
		return models.Token{}, f.err
	}
	return models.Token{AccessToken: validToken, TokenType: "Bearer", ExpiresIn: 3600}, nil
}

func newTestRouter(ledger *fakeLedger, auth fakeAuth, timeout time.Duration) http.Handler {
	if timeout == 0 {
		timeout = time.Second
	}
	return NewRouter(NewHandler(ledger, auth, fakeReadiness{}), fakeVerifier{}, timeout)
}

func doRequest(h http.Handler, method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+validToken)
	for k, v := range headers {
		if v == "" {
			req.Header.Del(k)
			continue
		}
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
