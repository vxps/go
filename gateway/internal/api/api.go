package api

import (
	"context"

	"gateway/internal/models"
)

type Ledger interface {
	SetBudget(ctx context.Context, req models.BudgetRequest) (models.Budget, error)
	ListBudgets(ctx context.Context) ([]models.Budget, error)
	AddTransaction(ctx context.Context, req models.TransactionRequest) (models.Transaction, error)
	ListTransactions(ctx context.Context) ([]models.Transaction, error)
	ReportSummary(ctx context.Context, from, to string) (models.Report, error)
	ImportTransactions(ctx context.Context, txs []models.TransactionRequest, workers int) (models.ImportResult, error)
	ImportCSV(ctx context.Context, data []byte, workers int) (models.ImportResult, error)
	ExportCSV(ctx context.Context) ([]byte, error)
}

type Auth interface {
	Register(ctx context.Context, creds models.Credentials) (models.User, error)
	Login(ctx context.Context, creds models.Credentials) (models.Token, error)
}

type TokenVerifier interface {
	Verify(token string) (int64, error)
}

type ReadinessChecker interface {
	Ready(ctx context.Context) error
}

type Handler struct {
	ledger Ledger
	auth   Auth
	ready  ReadinessChecker
}

func NewHandler(ledger Ledger, auth Auth, ready ReadinessChecker) *Handler {
	return &Handler{ledger: ledger, auth: auth, ready: ready}
}
