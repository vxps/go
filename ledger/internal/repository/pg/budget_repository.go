package pg

import (
	"context"
	"database/sql"
	"errors"

	"ledger/internal/domain"
)

type BudgetRepository struct {
	db *sql.DB
}

func NewBudgetRepository(db *sql.DB) *BudgetRepository {
	return &BudgetRepository{db: db}
}

func (r *BudgetRepository) Upsert(ctx context.Context, budget domain.Budget) (domain.Budget, error) {
	const query = `
		INSERT INTO budgets (user_id, category, limit_amount, period)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, category)
		DO UPDATE SET
			limit_amount = EXCLUDED.limit_amount,
			period = EXCLUDED.period`

	_, err := r.db.ExecContext(ctx, query, budget.UserID, budget.Category, budget.Limit, budget.Period)
	if err != nil {
		return domain.Budget{}, err
	}
	return budget, nil
}

func (r *BudgetRepository) GetByCategory(ctx context.Context, userID int64, category string) (domain.Budget, error) {
	const query = `
		SELECT category, limit_amount::bigint, COALESCE(period, '')
		FROM budgets
		WHERE user_id = $1 AND category = $2`

	budget := domain.Budget{UserID: userID}
	err := r.db.QueryRowContext(ctx, query, userID, category).Scan(&budget.Category, &budget.Limit, &budget.Period)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Budget{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Budget{}, err
	}
	return budget, nil
}

func (r *BudgetRepository) List(ctx context.Context, userID int64) ([]domain.Budget, error) {
	const query = `
		SELECT category, limit_amount::bigint, COALESCE(period, '')
		FROM budgets
		WHERE user_id = $1
		ORDER BY category`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	budgets := make([]domain.Budget, 0)
	for rows.Next() {
		budget := domain.Budget{UserID: userID}
		if err := rows.Scan(&budget.Category, &budget.Limit, &budget.Period); err != nil {
			return nil, err
		}
		budgets = append(budgets, budget)
	}
	return budgets, rows.Err()
}
