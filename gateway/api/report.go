package api

import (
	"encoding/json"
	"net/http"

	"ledger"
)

func GetReportSummary(w http.ResponseWriter, r *http.Request) {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	w.Header().Set("Content-Type", "application/json")

	if from == "" || to == "" {
		WriteJsonError(
			w,
			http.StatusBadRequest,
			"from and to are required",
		)
		return
	}

	report, err := ledger.GetReportSummary(
		r.Context(),
		from,
		to,
	)

	if err != nil {
		WriteJsonError(
			w,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(report)
}
