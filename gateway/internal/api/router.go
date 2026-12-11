package api

import (
	"net/http"
	"time"
)

func NewRouter(h *Handler, verifier TokenVerifier, timeout time.Duration) http.Handler {
	protected := http.NewServeMux()
	protected.HandleFunc("GET /api/budgets", h.ListBudgets)
	protected.HandleFunc("POST /api/budgets", h.SetBudget)
	protected.HandleFunc("GET /api/transactions", h.ListTransactions)
	protected.HandleFunc("POST /api/transactions", h.AddTransaction)
	protected.HandleFunc("POST /api/transactions/bulk", h.BulkImport)
	protected.HandleFunc("POST /api/transactions/import", h.ImportCSV)
	protected.HandleFunc("GET /api/transactions/export.csv", h.ExportCSV)
	protected.HandleFunc("GET /api/reports/summary", h.ReportSummary)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", h.Ping)
	mux.HandleFunc("GET /ready", h.Ready)
	mux.HandleFunc("GET /docs", h.Docs)
	mux.HandleFunc("GET /openapi.yaml", h.OpenAPI)
	mux.HandleFunc("POST /api/auth/register", h.Register)
	mux.HandleFunc("POST /api/auth/login", h.Login)
	mux.Handle("/api/", RequireAuth(verifier)(protected))

	return Logging(Timeout(timeout)(mux))
}
