package domain

import (
	"errors"
	"fmt"
)

var (
	ErrValidation     = errors.New("validation error")
	ErrBudgetExceeded = errors.New("budget exceeded")
	ErrNotFound       = errors.New("not found")
	ErrCacheMiss      = errors.New("cache miss")
)

var (
	ErrInvalidAmount = fmt.Errorf("%w: amount must be greater than zero", ErrValidation)
	ErrEmptyCategory = fmt.Errorf("%w: category must not be empty", ErrValidation)
	ErrInvalidDate   = fmt.Errorf("%w: date must be in YYYY-MM-DD format", ErrValidation)
	ErrInvalidLimit  = fmt.Errorf("%w: limit must be greater than zero", ErrValidation)
	ErrInvalidPeriod = fmt.Errorf("%w: from must not be after to", ErrValidation)
)
