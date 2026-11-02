package ledger

import (
	"database/sql"
	"errors"
)

var ErrBudgetExceeded = errors.New("budget exceeded")

type Transaction struct {
	ID          int
	Amount      int
	Category    string
	Description string
	Date        string
}

var transactions = make([]Transaction, 0)

func AddTransaction(tx Transaction) (Transaction, error) {
	if err := tx.Validate(); err != nil {
		return Transaction{}, err
	}

	var limit float64

	err := DB.QueryRow(`
		SELECT limit_amount::double precision
		FROM budgets
		WHERE category = $1
	`, tx.Category).Scan(&limit)

	if err != nil && err != sql.ErrNoRows {
		return Transaction{}, err
	}

	if err == nil {
		var spent float64

		err = DB.QueryRow(`
			SELECT COALESCE(SUM(amount), 0)::double precision
			FROM expenses
			WHERE category = $1
		`, tx.Category).Scan(&spent)

		if err != nil {
			return Transaction{}, err
		}

		if spent+float64(tx.Amount) > limit {
			return Transaction{}, ErrBudgetExceeded
		}
	}

	err = DB.QueryRow(`
		INSERT INTO expenses (
			amount, category, description, date
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`,
		tx.Amount,
		tx.Category,
		tx.Description,
		tx.Date,
	).Scan(&tx.ID)

	if err != nil {
		return Transaction{}, err
	}

	return tx, nil
}

func ListTransactions() ([]Transaction, error) {
	rows, err := DB.Query(`
		SELECT
			id,
			amount::double precision,
			category,
			COALESCE(description, ''),
			date::text
		FROM expenses
		ORDER BY date DESC, id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Transaction

	for rows.Next() {
		var tx Transaction

		err := rows.Scan(
			&tx.ID,
			&tx.Amount,
			&tx.Category,
			&tx.Description,
			&tx.Date,
		)
		if err != nil {
			return nil, err
		}

		result = append(result, tx)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func sumByCategory(category string) int {
	var total int

	for _, tx := range transactions {
		if tx.Category == category {
			total += tx.Amount
		}
	}

	return total
}

func Reset() {
	budgets = make(map[string]Budget)
	transactions = make([]Transaction, 0)
}
