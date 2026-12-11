package pg

import (
	"context"
	"database/sql"
	"time"

	"ledger/internal/domain"
)

type ExpenseRepository struct {
	db *sql.DB
}

func NewExpenseRepository(db *sql.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

func (r *ExpenseRepository) Add(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	const query = `
		INSERT INTO expenses (user_id, amount, category, description, date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	err := r.db.QueryRowContext(ctx, query, tx.UserID, tx.Amount, tx.Category, tx.Description, tx.Date).Scan(&tx.ID)
	if err != nil {
		return domain.Transaction{}, err
	}
	return tx, nil
}

func (r *ExpenseRepository) List(ctx context.Context, userID int64) ([]domain.Transaction, error) {
	const query = `
		SELECT id, amount::bigint, category, COALESCE(description, ''), to_char(date, 'YYYY-MM-DD')
		FROM expenses
		WHERE user_id = $1
		ORDER BY date DESC, id DESC`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	txs := make([]domain.Transaction, 0)
	for rows.Next() {
		tx := domain.Transaction{UserID: userID}
		if err := rows.Scan(&tx.ID, &tx.Amount, &tx.Category, &tx.Description, &tx.Date); err != nil {
			return nil, err
		}
		txs = append(txs, tx)
	}
	return txs, rows.Err()
}

func (r *ExpenseRepository) SumByCategory(ctx context.Context, userID int64, category string) (int, error) {
	const query = `
		SELECT COALESCE(SUM(amount), 0)::bigint
		FROM expenses
		WHERE user_id = $1 AND category = $2`

	var total int
	err := r.db.QueryRowContext(ctx, query, userID, category).Scan(&total)
	return total, err
}

func (r *ExpenseRepository) SumByCategoryPeriod(ctx context.Context, userID int64, category string, from, to time.Time) (int, error) {
	const query = `
		SELECT COALESCE(SUM(amount), 0)::bigint
		FROM expenses
		WHERE user_id = $1 AND category = $2 AND date BETWEEN $3::date AND $4::date`

	var total int
	err := r.db.QueryRowContext(ctx, query, userID, category, from.Format(domain.DateLayout), to.Format(domain.DateLayout)).Scan(&total)
	return total, err
}

func (r *ExpenseRepository) Categories(ctx context.Context, userID int64, from, to time.Time) ([]string, error) {
	const query = `
		SELECT DISTINCT category
		FROM expenses
		WHERE user_id = $1 AND date BETWEEN $2::date AND $3::date
		ORDER BY category`

	rows, err := r.db.QueryContext(ctx, query, userID, from.Format(domain.DateLayout), to.Format(domain.DateLayout))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]string, 0)
	for rows.Next() {
		var category string
		if err := rows.Scan(&category); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}
