package ledger

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
)

type Budget struct {
	Category string `json:"category"`
	Limit    int    `json:"limit"`
	Period   string `json:"period,omitempty"`
}

var budgets = make(map[string]Budget)

func GetBudgets() map[string]Budget {
	items, err := ListBudgets()
	if err != nil {
		log.Printf("GetBudgets: %v", err)
		return map[string]Budget{}
	}

	result := make(map[string]Budget, len(items))

	for _, b := range items {
		result[b.Category] = b
	}

	return result
}

func SetBudget(b Budget) error {
	if err := b.Validate(); err != nil {
		return err
	}

	_, err := DB.Exec(`
		INSERT INTO budgets (category, limit_amount, period)
		VALUES ($1, $2, $3)
		ON CONFLICT (category)
		DO UPDATE SET
			limit_amount = EXCLUDED.limit_amount,
			period = EXCLUDED.period
	`, b.Category, b.Limit, b.Period)

	return err
}

func LoadBudgets(r io.Reader) error {
	var loadedBudgets []Budget

	decoder := json.NewDecoder(r)

	if err := decoder.Decode(&loadedBudgets); err != nil {
		return fmt.Errorf("failed to decode budgets: %w", err)
	}

	for _, budget := range loadedBudgets {
		if err := SetBudget(budget); err != nil {
			return fmt.Errorf(
				"failed to load budget for category %q: %w",
				budget.Category,
				err,
			)
		}
	}

	return nil
}

func ListBudgets() ([]Budget, error) {
	rows, err := DB.Query(`
		SELECT category, limit_amount::double precision, period
		FROM budgets
		ORDER BY category
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Budget

	for rows.Next() {
		var b Budget

		err := rows.Scan(
			&b.Category,
			&b.Limit,
			&b.Period,
		)
		if err != nil {
			return nil, err
		}

		result = append(result, b)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
