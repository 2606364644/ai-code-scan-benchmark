package service

import (
	"fmt"

	"finquery09/internal/model"
	"finquery09/internal/repository"
	"finquery09/internal/util"
)

type opHandlerFn func(req *model.FinanceQueryRequest) (*model.FinanceQueryResponse, error)

type FinanceService struct {
	financeRepo *repository.FinanceRepository
	opHandlers  map[string]opHandlerFn
}

func NewFinanceService(financeRepo *repository.FinanceRepository) *FinanceService {
	svc := &FinanceService{financeRepo: financeRepo}
	svc.opHandlers = map[string]opHandlerFn{
		"cross_table": svc.handleCrossTable,
		"summary":     svc.handleSummary,
		"history":     svc.handleHistory,
		"balance":     svc.handleBalance,
		"pivot":       svc.handlePivot,
		"export":      svc.handleExport,
	}
	return svc
}

func (s *FinanceService) ProcessQuery(req *model.FinanceQueryRequest) (*model.FinanceQueryResponse, error) {
	if err := util.ValidateQuerySchema(util.QuerySchema{
		OpType:    req.OpType,
		TableName: req.TableName,
	}); err != nil {
		return nil, fmt.Errorf("schema validation failed: %w", err)
	}

	handler, ok := s.opHandlers[req.OpType]
	if !ok {
		return nil, fmt.Errorf("unknown op_type: %s", req.OpType)
	}
	return handler(req)
}

func (s *FinanceService) handleCrossTable(req *model.FinanceQueryRequest) (*model.FinanceQueryResponse, error) {
	if !util.ValidateTableNamePrefix(req.TableName) {
		return nil, fmt.Errorf("invalid table name: %s", req.TableName)
	}

	data, err := s.financeRepo.QueryTable(req.TableName, req.AccountID)
	if err != nil {
		return nil, fmt.Errorf("cross_table query failed: %w", err)
	}
	return &model.FinanceQueryResponse{
		Success: true,
		OpType:  "cross_table",
		Data:    data,
		Total:   len(data),
	}, nil
}

func (s *FinanceService) handleSummary(req *model.FinanceQueryRequest) (*model.FinanceQueryResponse, error) {
	summary, err := s.financeRepo.GetAccountSummary(req.AccountID)
	if err != nil {
		return nil, fmt.Errorf("summary query failed: %w", err)
	}
	return &model.FinanceQueryResponse{
		Success: true,
		OpType:  "summary",
		Data:    summary,
		Total:   1,
	}, nil
}

func (s *FinanceService) handleHistory(req *model.FinanceQueryRequest) (*model.FinanceQueryResponse, error) {
	if req.StartDate == "" || req.EndDate == "" {
		return nil, fmt.Errorf("start_date and end_date are required for history op")
	}
	txns, err := s.financeRepo.GetTransactionsByDate(req.AccountID, req.StartDate, req.EndDate)
	if err != nil {
		return nil, fmt.Errorf("history query failed: %w", err)
	}
	return &model.FinanceQueryResponse{
		Success: true,
		OpType:  "history",
		Data:    txns,
		Total:   len(txns),
	}, nil
}

func (s *FinanceService) handleBalance(req *model.FinanceQueryRequest) (*model.FinanceQueryResponse, error) {
	account, err := s.financeRepo.GetAccountByID(req.AccountID)
	if err != nil {
		return nil, fmt.Errorf("balance query failed: %w", err)
	}
	balanceInfo := map[string]interface{}{
		"account_id": account.ID,
		"balance":    account.Balance,
		"currency":   account.Currency,
	}
	return &model.FinanceQueryResponse{
		Success: true,
		OpType:  "balance",
		Data:    balanceInfo,
		Total:   1,
	}, nil
}

func (s *FinanceService) handlePivot(req *model.FinanceQueryRequest) (*model.FinanceQueryResponse, error) {
	data, err := s.financeRepo.GetPivotData(req.AccountID, req.PivotBy)
	if err != nil {
		return nil, fmt.Errorf("pivot query failed: %w", err)
	}
	return &model.FinanceQueryResponse{
		Success: true,
		OpType:  "pivot",
		Data:    data,
		Total:   len(data),
	}, nil
}

func (s *FinanceService) handleExport(req *model.FinanceQueryRequest) (*model.FinanceQueryResponse, error) {
	if req.StartDate == "" || req.EndDate == "" {
		return nil, fmt.Errorf("start_date and end_date are required for export op")
	}
	txns, err := s.financeRepo.ExportTransactions(req.AccountID, req.StartDate, req.EndDate)
	if err != nil {
		return nil, fmt.Errorf("export failed: %w", err)
	}
	return &model.FinanceQueryResponse{
		Success: true,
		OpType:  "export",
		Data:    txns,
		Total:   len(txns),
	}, nil
}
