package api

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"gateway/internal/models"
)

const (
	maxBulkItems = 10000
	maxCSVSize   = 10 << 20
)

func (h *Handler) BulkImport(w http.ResponseWriter, r *http.Request) {
	workers, ok := workersParam(w, r)
	if !ok {
		return
	}

	var txs []models.TransactionRequest
	if !decodeJSON(w, r, &txs) {
		return
	}
	if len(txs) == 0 {
		writeError(w, http.StatusBadRequest, "request body must be a non-empty array")
		return
	}
	if len(txs) > maxBulkItems {
		writeError(w, http.StatusBadRequest, "too many transactions in one request")
		return
	}

	result, err := h.ledger.ImportTransactions(r.Context(), txs, workers)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) ImportCSV(w http.ResponseWriter, r *http.Request) {
	workers, ok := workersParam(w, r)
	if !ok {
		return
	}

	data, err := readCSV(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.ledger.ImportCSV(r.Context(), data, workers)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	data, err := h.ledger.ExportCSV(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="transactions.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func readCSV(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCSVSize)

	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		file, _, err := r.FormFile("file")
		if err != nil {
			return nil, errors.New("multipart form must contain a file field")
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			return nil, errors.New("cannot read uploaded file")
		}
		return data, nil
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, errors.New("cannot read request body")
	}
	if len(data) == 0 {
		return nil, errors.New("csv body is empty")
	}
	return data, nil
}

func workersParam(w http.ResponseWriter, r *http.Request) (int, bool) {
	raw := r.URL.Query().Get("workers")
	if raw == "" {
		return 0, true
	}

	workers, err := strconv.Atoi(raw)
	if err != nil || workers < 1 {
		writeError(w, http.StatusBadRequest, "workers must be a positive integer")
		return 0, false
	}
	return workers, true
}
