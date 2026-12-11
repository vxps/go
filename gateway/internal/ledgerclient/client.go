package ledgerclient

import (
	"context"
	"strconv"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/emptypb"

	"gateway/internal/models"
	"gateway/internal/userctx"
	ledgerv1 "gateway/ledger/v1"
)

const userIDHeader = "x-user-id"

type Client struct {
	api ledgerv1.LedgerServiceClient
}

func New(conn grpc.ClientConnInterface) *Client {
	return &Client{api: ledgerv1.NewLedgerServiceClient(conn)}
}

func (c *Client) SetBudget(ctx context.Context, req models.BudgetRequest) (models.Budget, error) {
	resp, err := c.api.SetBudget(withUser(ctx), &ledgerv1.CreateBudgetRequest{
		Category: req.Category,
		Limit:    int64(req.Limit),
		Period:   req.Period,
	})
	if err != nil {
		return models.Budget{}, err
	}
	return toBudget(resp), nil
}

func (c *Client) ListBudgets(ctx context.Context) ([]models.Budget, error) {
	resp, err := c.api.ListBudgets(withUser(ctx), &emptypb.Empty{})
	if err != nil {
		return nil, err
	}

	budgets := make([]models.Budget, 0, len(resp.GetBudgets()))
	for _, b := range resp.GetBudgets() {
		budgets = append(budgets, toBudget(b))
	}
	return budgets, nil
}

func (c *Client) AddTransaction(ctx context.Context, req models.TransactionRequest) (models.Transaction, error) {
	resp, err := c.api.AddTransaction(withUser(ctx), toCreateTransaction(req))
	if err != nil {
		return models.Transaction{}, err
	}
	return toTransaction(resp), nil
}

func (c *Client) ListTransactions(ctx context.Context) ([]models.Transaction, error) {
	resp, err := c.api.ListTransactions(withUser(ctx), &emptypb.Empty{})
	if err != nil {
		return nil, err
	}

	txs := make([]models.Transaction, 0, len(resp.GetTransactions()))
	for _, tx := range resp.GetTransactions() {
		txs = append(txs, toTransaction(tx))
	}
	return txs, nil
}

func (c *Client) ReportSummary(ctx context.Context, from, to string) (models.Report, error) {
	resp, err := c.api.GetReportSummary(withUser(ctx), &ledgerv1.ReportSummaryRequest{From: from, To: to})
	if err != nil {
		return models.Report{}, err
	}

	report := models.Report{
		From:       resp.GetFrom(),
		To:         resp.GetTo(),
		Total:      int(resp.GetTotal()),
		Totals:     resp.GetTotals(),
		Categories: make([]models.CategorySummary, 0, len(resp.GetCategories())),
	}
	if report.Totals == nil {
		report.Totals = map[string]float64{}
	}
	for _, c := range resp.GetCategories() {
		report.Categories = append(report.Categories, models.CategorySummary{
			Category: c.GetCategory(),
			Spent:    int(c.GetSpent()),
			Limit:    int(c.GetLimit()),
			Percent:  c.GetPercent(),
		})
	}
	return report, nil
}

func (c *Client) ImportTransactions(ctx context.Context, txs []models.TransactionRequest, workers int) (models.ImportResult, error) {
	req := &ledgerv1.ImportTransactionsRequest{
		Transactions: make([]*ledgerv1.CreateTransactionRequest, 0, len(txs)),
		Workers:      int32(workers),
	}
	for _, tx := range txs {
		req.Transactions = append(req.Transactions, toCreateTransaction(tx))
	}

	resp, err := c.api.ImportTransactions(withUser(ctx), req)
	if err != nil {
		return models.ImportResult{}, err
	}
	return toImportResult(resp), nil
}

func (c *Client) ImportCSV(ctx context.Context, data []byte, workers int) (models.ImportResult, error) {
	resp, err := c.api.ImportCSV(withUser(ctx), &ledgerv1.ImportCSVRequest{Data: data, Workers: int32(workers)})
	if err != nil {
		return models.ImportResult{}, err
	}
	return toImportResult(resp), nil
}

func (c *Client) ExportCSV(ctx context.Context) ([]byte, error) {
	resp, err := c.api.ExportCSV(withUser(ctx), &emptypb.Empty{})
	if err != nil {
		return nil, err
	}
	return resp.GetData(), nil
}

func withUser(ctx context.Context) context.Context {
	userID, ok := userctx.UserID(ctx)
	if !ok {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, userIDHeader, strconv.FormatInt(userID, 10))
}

func toCreateTransaction(req models.TransactionRequest) *ledgerv1.CreateTransactionRequest {
	return &ledgerv1.CreateTransactionRequest{
		Amount:      int64(req.Amount),
		Category:    req.Category,
		Description: req.Description,
		Date:        req.Date,
	}
}

func toTransaction(tx *ledgerv1.Transaction) models.Transaction {
	return models.Transaction{
		ID:          tx.GetId(),
		Amount:      int(tx.GetAmount()),
		Category:    tx.GetCategory(),
		Description: tx.GetDescription(),
		Date:        tx.GetDate(),
	}
}

func toBudget(b *ledgerv1.Budget) models.Budget {
	return models.Budget{
		Category: b.GetCategory(),
		Limit:    int(b.GetLimit()),
		Period:   b.GetPeriod(),
	}
}

func toImportResult(resp *ledgerv1.ImportTransactionsResponse) models.ImportResult {
	result := models.ImportResult{
		Accepted: int(resp.GetAccepted()),
		Rejected: int(resp.GetRejected()),
		Errors:   make([]models.ImportError, 0, len(resp.GetErrors())),
	}
	for _, e := range resp.GetErrors() {
		result.Errors = append(result.Errors, models.ImportError{Index: int(e.GetIndex()), Error: e.GetMessage()})
	}
	return result
}
