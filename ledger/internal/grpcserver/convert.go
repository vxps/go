package grpcserver

import (
	"ledger/internal/domain"
	ledgerv1 "ledger/ledger/v1"
)

func transactionFromRequest(req *ledgerv1.CreateTransactionRequest) domain.Transaction {
	return domain.Transaction{
		Amount:      int(req.GetAmount()),
		Category:    req.GetCategory(),
		Description: req.GetDescription(),
		Date:        req.GetDate(),
	}
}

func budgetFromRequest(req *ledgerv1.CreateBudgetRequest) domain.Budget {
	return domain.Budget{
		Category: req.GetCategory(),
		Limit:    int(req.GetLimit()),
		Period:   req.GetPeriod(),
	}
}

func toProtoTransaction(tx domain.Transaction) *ledgerv1.Transaction {
	return &ledgerv1.Transaction{
		Id:          tx.ID,
		Amount:      int64(tx.Amount),
		Category:    tx.Category,
		Description: tx.Description,
		Date:        tx.Date,
	}
}

func toProtoBudget(b domain.Budget) *ledgerv1.Budget {
	return &ledgerv1.Budget{
		Category: b.Category,
		Limit:    int64(b.Limit),
		Period:   b.Period,
	}
}

func toProtoReport(report domain.ReportSummary) *ledgerv1.ReportSummaryResponse {
	resp := &ledgerv1.ReportSummaryResponse{
		Totals:     make(map[string]float64, len(report.Categories)),
		From:       report.From,
		To:         report.To,
		Total:      int64(report.Total),
		Categories: make([]*ledgerv1.CategorySummary, 0, len(report.Categories)),
	}
	for _, c := range report.Categories {
		resp.Totals[c.Category] = float64(c.Spent)
		resp.Categories = append(resp.Categories, &ledgerv1.CategorySummary{
			Category: c.Category,
			Spent:    int64(c.Spent),
			Limit:    int64(c.Limit),
			Percent:  c.Percent,
		})
	}
	return resp
}

func toProtoImportResult(result domain.ImportResult) *ledgerv1.ImportTransactionsResponse {
	resp := &ledgerv1.ImportTransactionsResponse{
		Accepted: int32(result.Accepted),
		Rejected: int32(result.Rejected),
		Errors:   make([]*ledgerv1.ImportError, 0, len(result.Errors)),
	}
	for _, e := range result.Errors {
		resp.Errors = append(resp.Errors, &ledgerv1.ImportError{
			Index:   int32(e.Index),
			Message: e.Message,
		})
	}
	return resp
}
