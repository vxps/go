package main

import (
	"gateway/api"
	"ledger"
	"log"
	"net/http"
	"time"
)

func main() {
	if err := ledger.InitDB(); err != nil {
		log.Fatal("PostgreSQL initialization failed: ", err)
	}
	defer ledger.CloseDB()

	if err := ledger.InitRedis(); err != nil {
		log.Fatal("Redis initialization failed: ", err)
	}
	defer ledger.Redis.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/budgets", api.GetBudgets)
	mux.HandleFunc("GET /api/transactions", api.GetTransaction)
	mux.HandleFunc("POST /api/budgets", api.SetBudget)
	mux.HandleFunc("POST /api/transactions", api.SetTransaction)
	mux.HandleFunc("GET /api/reports/summary", api.GetReportSummary)

	if err := http.ListenAndServe(":8080", Log(mux)); err != nil {
		log.Fatal(err)
	}
}

func Log(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(t))
	})
}
