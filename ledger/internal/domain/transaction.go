package domain

import (
	"strings"
	"time"
)

const DateLayout = "2006-01-02"

type Validatable interface {
	Validate() error
}

type Transaction struct {
	ID          int64
	UserID      int64
	Amount      int
	Category    string
	Description string
	Date        string
}

func (t Transaction) Validate() error {
	if t.Amount <= 0 {
		return ErrInvalidAmount
	}
	if strings.TrimSpace(t.Category) == "" {
		return ErrEmptyCategory
	}
	if _, err := time.Parse(DateLayout, t.Date); err != nil {
		return ErrInvalidDate
	}
	return nil
}
