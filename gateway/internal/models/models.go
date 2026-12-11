package models

import (
	"errors"
	"strings"
	"time"
)

const DateLayout = "2006-01-02"

var (
	ErrInvalidAmount  = errors.New("amount must be greater than zero")
	ErrEmptyCategory  = errors.New("category must not be empty")
	ErrInvalidDate    = errors.New("date must be in YYYY-MM-DD format")
	ErrInvalidLimit   = errors.New("limit must be greater than zero")
	ErrEmptyLogin     = errors.New("login must not be empty")
	ErrEmptyPassword  = errors.New("password must not be empty")
	ErrPeriodRequired = errors.New("from and to are required")
	ErrInvalidPeriod  = errors.New("from and to must be in YYYY-MM-DD format")
	ErrReversedPeriod = errors.New("from must not be after to")
)

type TransactionRequest struct {
	Amount      int    `json:"amount"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Date        string `json:"date"`
}

func (r TransactionRequest) Validate() error {
	if r.Amount <= 0 {
		return ErrInvalidAmount
	}
	if strings.TrimSpace(r.Category) == "" {
		return ErrEmptyCategory
	}
	if _, err := time.Parse(DateLayout, r.Date); err != nil {
		return ErrInvalidDate
	}
	return nil
}

type Transaction struct {
	ID          int64  `json:"id"`
	Amount      int    `json:"amount"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Date        string `json:"date"`
}

type BudgetRequest struct {
	Category string `json:"category"`
	Limit    int    `json:"limit"`
	Period   string `json:"period"`
}

func (r BudgetRequest) Validate() error {
	if strings.TrimSpace(r.Category) == "" {
		return ErrEmptyCategory
	}
	if r.Limit <= 0 {
		return ErrInvalidLimit
	}
	return nil
}

type Budget struct {
	Category string `json:"category"`
	Limit    int    `json:"limit"`
	Period   string `json:"period,omitempty"`
}

type CategorySummary struct {
	Category string  `json:"category"`
	Spent    int     `json:"spent"`
	Limit    int     `json:"limit"`
	Percent  float64 `json:"percent"`
}

type Report struct {
	From       string             `json:"from"`
	To         string             `json:"to"`
	Total      int                `json:"total"`
	Totals     map[string]float64 `json:"totals"`
	Categories []CategorySummary  `json:"categories"`
}

func ValidatePeriod(from, to string) error {
	if from == "" || to == "" {
		return ErrPeriodRequired
	}
	start, err := time.Parse(DateLayout, from)
	if err != nil {
		return ErrInvalidPeriod
	}
	end, err := time.Parse(DateLayout, to)
	if err != nil {
		return ErrInvalidPeriod
	}
	if start.After(end) {
		return ErrReversedPeriod
	}
	return nil
}

type ImportError struct {
	Index int    `json:"index"`
	Error string `json:"error"`
}

type ImportResult struct {
	Accepted int           `json:"accepted"`
	Rejected int           `json:"rejected"`
	Errors   []ImportError `json:"errors"`
}

type Credentials struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (c Credentials) Validate() error {
	if strings.TrimSpace(c.Login) == "" {
		return ErrEmptyLogin
	}
	if c.Password == "" {
		return ErrEmptyPassword
	}
	return nil
}

type User struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
}

type Token struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
