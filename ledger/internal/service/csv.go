package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"ledger/internal/domain"
)

var exportHeader = []string{"id", "date", "category", "amount", "description"}

type csvRow struct {
	line int
	tx   domain.Transaction
}

func (s *LedgerService) ImportCSV(ctx context.Context, userID int64, data []byte, workers int) (domain.ImportResult, error) {
	rows, rowErrors, err := parseTransactionsCSV(data)
	if err != nil {
		return domain.ImportResult{}, err
	}

	txs := make([]domain.Transaction, len(rows))
	for i, row := range rows {
		txs[i] = row.tx
	}

	result, importErr := s.ImportTransactions(ctx, userID, txs, workers)

	for i := range result.Errors {
		result.Errors[i].Index = rows[result.Errors[i].Index].line
	}
	result.Rejected += len(rowErrors)
	result.Errors = append(result.Errors, rowErrors...)
	sort.Slice(result.Errors, func(i, j int) bool {
		return result.Errors[i].Index < result.Errors[j].Index
	})

	return result, importErr
}

func (s *LedgerService) ExportCSV(ctx context.Context, userID int64) ([]byte, error) {
	txs, err := s.expenses.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	if err := writer.Write(exportHeader); err != nil {
		return nil, err
	}
	for _, tx := range txs {
		record := []string{
			strconv.FormatInt(tx.ID, 10),
			tx.Date,
			tx.Category,
			strconv.Itoa(tx.Amount),
			tx.Description,
		}
		if err := writer.Write(record); err != nil {
			return nil, err
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func parseTransactionsCSV(data []byte) ([]csvRow, []domain.ImportError, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil, fmt.Errorf("%w: csv file is empty", domain.ErrValidation)
	}

	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = detectDelimiter(data)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("%w: cannot read csv header: %v", domain.ErrValidation, err)
	}

	columns, err := mapColumns(header)
	if err != nil {
		return nil, nil, err
	}

	var rows []csvRow
	var rowErrors []domain.ImportError

	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}

		var parseErr *csv.ParseError
		if errors.As(err, &parseErr) {
			rowErrors = append(rowErrors, domain.ImportError{Index: parseErr.Line, Message: parseErr.Err.Error()})
			continue
		}
		if err != nil {
			return nil, nil, fmt.Errorf("read csv: %w", err)
		}

		line, _ := reader.FieldPos(0)
		tx, err := columns.transaction(record)
		if err != nil {
			rowErrors = append(rowErrors, domain.ImportError{Index: line, Message: err.Error()})
			continue
		}
		rows = append(rows, csvRow{line: line, tx: tx})
	}

	if len(rows) == 0 && len(rowErrors) == 0 {
		return nil, nil, fmt.Errorf("%w: csv file has no rows", domain.ErrValidation)
	}
	return rows, rowErrors, nil
}

type csvColumns struct {
	date        int
	category    int
	amount      int
	description int
}

func mapColumns(header []string) (csvColumns, error) {
	columns := csvColumns{date: -1, category: -1, amount: -1, description: -1}

	for i, name := range header {
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "date":
			columns.date = i
		case "category":
			columns.category = i
		case "amount":
			columns.amount = i
		case "description":
			columns.description = i
		}
	}

	if columns.date < 0 || columns.category < 0 || columns.amount < 0 {
		return csvColumns{}, fmt.Errorf("%w: csv header must contain date, category and amount", domain.ErrValidation)
	}
	return columns, nil
}

func (c csvColumns) transaction(record []string) (domain.Transaction, error) {
	field := func(i int) string {
		if i < 0 || i >= len(record) {
			return ""
		}
		return strings.TrimSpace(record[i])
	}

	amount, err := parseAmount(field(c.amount))
	if err != nil {
		return domain.Transaction{}, err
	}

	date, err := parseDate(field(c.date))
	if err != nil {
		return domain.Transaction{}, err
	}

	return domain.Transaction{
		Amount:      amount,
		Category:    field(c.category),
		Description: field(c.description),
		Date:        date,
	}, nil
}

func parseAmount(value string) (int, error) {
	value = strings.NewReplacer(" ", "", " ", "").Replace(value)
	amount, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%w: amount %q must be an integer", domain.ErrValidation, value)
	}
	return amount, nil
}

func parseDate(value string) (string, error) {
	if _, err := time.Parse(domain.DateLayout, value); err == nil {
		return value, nil
	}
	if t, err := time.Parse("02.01.2006", value); err == nil {
		return t.Format(domain.DateLayout), nil
	}
	return "", domain.ErrInvalidDate
}

func detectDelimiter(data []byte) rune {
	firstLine, _, _ := bytes.Cut(data, []byte("\n"))
	if bytes.Count(firstLine, []byte(";")) > bytes.Count(firstLine, []byte(",")) {
		return ';'
	}
	return ','
}
