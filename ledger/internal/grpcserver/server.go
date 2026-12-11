package grpcserver

import (
	"context"
	"strconv"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"ledger/internal/domain"
	"ledger/internal/service"
	ledgerv1 "ledger/ledger/v1"
)

const UserIDHeader = "x-user-id"

type Server struct {
	ledgerv1.UnimplementedLedgerServiceServer
	svc service.Service
}

func New(svc service.Service) *Server {
	return &Server{svc: svc}
}

func (s *Server) AddTransaction(ctx context.Context, req *ledgerv1.CreateTransactionRequest) (*ledgerv1.Transaction, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	created, err := s.svc.AddTransaction(ctx, userID, transactionFromRequest(req))
	if err != nil {
		return nil, toStatusError(err)
	}
	return toProtoTransaction(created), nil
}

func (s *Server) ListTransactions(ctx context.Context, _ *emptypb.Empty) (*ledgerv1.ListTransactionsResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	txs, err := s.svc.ListTransactions(ctx, userID)
	if err != nil {
		return nil, toStatusError(err)
	}

	resp := &ledgerv1.ListTransactionsResponse{
		Transactions: make([]*ledgerv1.Transaction, 0, len(txs)),
	}
	for _, tx := range txs {
		resp.Transactions = append(resp.Transactions, toProtoTransaction(tx))
	}
	return resp, nil
}

func (s *Server) SetBudget(ctx context.Context, req *ledgerv1.CreateBudgetRequest) (*ledgerv1.Budget, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	saved, err := s.svc.SetBudget(ctx, userID, budgetFromRequest(req))
	if err != nil {
		return nil, toStatusError(err)
	}
	return toProtoBudget(saved), nil
}

func (s *Server) ListBudgets(ctx context.Context, _ *emptypb.Empty) (*ledgerv1.ListBudgetsResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	budgets, err := s.svc.ListBudgets(ctx, userID)
	if err != nil {
		return nil, toStatusError(err)
	}

	resp := &ledgerv1.ListBudgetsResponse{
		Budgets: make([]*ledgerv1.Budget, 0, len(budgets)),
	}
	for _, b := range budgets {
		resp.Budgets = append(resp.Budgets, toProtoBudget(b))
	}
	return resp, nil
}

func (s *Server) GetReportSummary(ctx context.Context, req *ledgerv1.ReportSummaryRequest) (*ledgerv1.ReportSummaryResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	report, err := s.svc.GetReportSummary(ctx, userID, req.GetFrom(), req.GetTo())
	if err != nil {
		return nil, toStatusError(err)
	}
	return toProtoReport(report), nil
}

func (s *Server) ImportTransactions(ctx context.Context, req *ledgerv1.ImportTransactionsRequest) (*ledgerv1.ImportTransactionsResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	txs := make([]domain.Transaction, 0, len(req.GetTransactions()))
	for _, item := range req.GetTransactions() {
		txs = append(txs, transactionFromRequest(item))
	}

	result, err := s.svc.ImportTransactions(ctx, userID, txs, int(req.GetWorkers()))
	if err != nil {
		return nil, importStatusError(err, result)
	}
	return toProtoImportResult(result), nil
}

func (s *Server) ImportCSV(ctx context.Context, req *ledgerv1.ImportCSVRequest) (*ledgerv1.ImportTransactionsResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	result, err := s.svc.ImportCSV(ctx, userID, req.GetData(), int(req.GetWorkers()))
	if err != nil {
		return nil, importStatusError(err, result)
	}
	return toProtoImportResult(result), nil
}

func (s *Server) ExportCSV(ctx context.Context, _ *emptypb.Empty) (*ledgerv1.ExportCSVResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	data, err := s.svc.ExportCSV(ctx, userID)
	if err != nil {
		return nil, toStatusError(err)
	}
	return &ledgerv1.ExportCSVResponse{Data: data}, nil
}

func userIDFromContext(ctx context.Context) (int64, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return 0, status.Error(codes.Unauthenticated, "user id is missing")
	}

	values := md.Get(UserIDHeader)
	if len(values) == 0 {
		return 0, status.Error(codes.Unauthenticated, "user id is missing")
	}

	userID, err := strconv.ParseInt(values[0], 10, 64)
	if err != nil || userID <= 0 {
		return 0, status.Error(codes.Unauthenticated, "user id is invalid")
	}
	return userID, nil
}
